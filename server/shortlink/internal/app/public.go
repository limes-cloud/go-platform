package app

import (
	stdhtml "html"
	"io"
	stdhttp "net/http"
	"strings"

	khttp "github.com/go-kratos/kratos/v2/transport/http"

	apierrors "github.com/limes-cloud/shortlink/api/errors"
	"github.com/limes-cloud/shortlink/internal/core"
	"github.com/limes-cloud/shortlink/internal/domain/entity"
)

const (
	publicPathPrefix = "/shortlink/open/"
	healthPath       = "/healthz"
)

// ServeLink 返回公共短链内容。
func (h *Shortlink) ServeLink(kctx khttp.Context, ctx core.Context) error {
	code := strings.TrimSpace(kctx.Vars().Get("code"))
	item, err := h.srv.ResolveLink(ctx, code)
	if err != nil {
		switch {
		case apierrors.IsShortlinkNotFoundError(err):
			writePublicError(kctx, stdhttp.StatusNotFound, "短链不存在")
		default:
			ctx.Logger().Warnw("msg", "serve shortlink error", "code", code, "err", err.Error())
			writePublicError(kctx, stdhttp.StatusInternalServerError, "短链解析失败")
		}
		return nil
	}
	if kctx.Request().Method == stdhttp.MethodGet {
		h.analytics.Record(
			item,
			ctx.ClientIP(),
			ctx.UserAgent(),
			kctx.Request().Referer(),
		)
	}

	response := kctx.Response()
	response.Header().Set("Cache-Control", "no-store")
	response.Header().Set("Referrer-Policy", "no-referrer")
	if item.Kind == entity.LinkKindRedirect {
		stdhttp.Redirect(response, kctx.Request(), item.Content, stdhttp.StatusFound)
		return nil
	}

	response.Header().Set("Content-Type", "text/html; charset=utf-8")
	response.Header().Set("X-Content-Type-Options", "nosniff")
	if kctx.Request().Method == stdhttp.MethodHead {
		response.WriteHeader(stdhttp.StatusOK)
		return nil
	}
	_, err = io.WriteString(response, renderHTML(item.Content))
	return err
}

func renderHTML(content string) string {
	if entity.IsFullHTMLDocument(content) {
		return content
	}
	return "<!doctype html><html><head><meta charset=\"utf-8\">" +
		"<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"></head><body>" +
		content + "</body></html>"
}

func writePublicError(kctx khttp.Context, status int, message string) {
	response := kctx.Response()
	response.Header().Set("Content-Type", "text/plain; charset=utf-8")
	response.Header().Set("Cache-Control", "no-store")
	response.WriteHeader(status)
	if kctx.Request().Method != stdhttp.MethodHead {
		_, _ = io.WriteString(response, stdhtml.EscapeString(message))
	}
}

func serveHealth(response stdhttp.ResponseWriter, request *stdhttp.Request) {
	if request.Method != stdhttp.MethodGet && request.Method != stdhttp.MethodHead {
		response.Header().Set("Allow", "GET, HEAD")
		stdhttp.Error(response, "method not allowed", stdhttp.StatusMethodNotAllowed)
		return
	}
	response.Header().Set("Content-Type", "text/plain; charset=utf-8")
	response.WriteHeader(stdhttp.StatusOK)
	if request.Method != stdhttp.MethodHead {
		_, _ = io.WriteString(response, "ok\n")
	}
}
