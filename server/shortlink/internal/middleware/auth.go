package middleware

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	kerrors "github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	jsoniter "github.com/json-iterator/go"
	"github.com/limes-cloud/kratosx/library/signature"
	"github.com/limes-cloud/manager/api/authorize"
)

const (
	adminPathPrefix  = "/shortlink/admin"
	publicPathPrefix = "/shortlink/open"
	healthPath       = "/healthz"
	signTimeHeader   = "x-md-sign-time"
	signTokenHeader  = "x-md-sign-token"
)

// ManagerAuth 对公共短链和健康检查跳过 Manager JWT 解析。
func ManagerAuth() middleware.Middleware {
	managerAuth := authorize.AuthMiddleware()
	return func(handler middleware.Handler) middleware.Handler {
		next := managerAuth(handler)
		return func(ctx context.Context, req any) (any, error) {
			if r, ok := khttp.RequestFromServerContext(ctx); ok &&
				(isPublicPath(r.URL.Path) || r.URL.Path == healthPath) {
				return handler(ctx, req)
			}
			return next(ctx, req)
		}
	}
}

// AdminAuth 要求后台接口具有 Manager 登录身份或有效离线签名。
func AdminAuth() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			r, isHTTP := khttp.RequestFromServerContext(ctx)
			if isHTTP {
				if r.Method == http.MethodOptions {
					return handler(ctx, req)
				}
				if !hasPathPrefix(r.URL.Path, adminPathPrefix) {
					return handler(ctx, req)
				}
				if authorize.Get(ctx) != nil {
					return handler(ctx, req)
				}
			} else if isHealthOperation(ctx) || authorize.Get(ctx) != nil {
				return handler(ctx, req)
			}

			if err := verifySignature(ctx, r, req); err != nil {
				return nil, kerrors.Unauthorized("SignatureInvalid", "缺少登录身份或有效调用签名")
			}
			return handler(ctx, req)
		}
	}
}

func isPublicPath(path string) bool {
	return path == publicPathPrefix || strings.HasPrefix(path, publicPathPrefix+"/")
}

func hasPathPrefix(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

func verifySignature(ctx context.Context, r *http.Request, req any) error {
	sig := signature.Instance()
	if signatureUnavailable(sig) {
		return kerrors.Unauthorized("SignatureInvalid", "签名配置未初始化")
	}

	var timestamp, token string
	if r != nil {
		timestamp = r.Header.Get(signTimeHeader)
		token = r.Header.Get(signTokenHeader)
	} else {
		tr, ok := transport.FromServerContext(ctx)
		if !ok {
			return kerrors.Unauthorized("SignatureInvalid", "无法读取签名请求")
		}
		timestamp = tr.RequestHeader().Get(signTimeHeader)
		token = tr.RequestHeader().Get(signTokenHeader)
	}
	if timestamp == "" || token == "" {
		return kerrors.Unauthorized("SignatureInvalid", "缺少签名请求头")
	}
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return kerrors.Unauthorized("SignatureInvalid", "签名时间格式错误")
	}
	content, err := signatureContent(r, req)
	if err != nil {
		return err
	}
	if err := sig.Verify(content, token, ts); err != nil {
		return kerrors.Unauthorized("SignatureInvalid", "调用签名无效或已过期")
	}
	return nil
}

func signatureUnavailable(sig signature.Signature) bool {
	if sig == nil {
		return true
	}
	value := reflect.ValueOf(sig)
	return value.Kind() == reflect.Pointer && value.IsNil()
}

func signatureContent(r *http.Request, req any) ([]byte, error) {
	if r == nil {
		return jsoniter.Marshal(req)
	}
	switch r.Method {
	case http.MethodGet, http.MethodDelete, http.MethodHead:
		return []byte(r.URL.Query().Encode()), nil
	default:
		if r.Body == nil {
			return nil, nil
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		return body, nil
	}
}

func isHealthOperation(ctx context.Context) bool {
	tr, ok := transport.FromServerContext(ctx)
	if !ok {
		return false
	}
	op := strings.ToLower(tr.Operation())
	return strings.Contains(op, "grpc.health") || strings.Contains(op, "health.check")
}
