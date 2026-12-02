package service

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"github.com/limes-cloud/kratosx/library/lock"

	apierrors "github.com/limes-cloud/amei/api/errors"
	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/types"
)

const (
	qrStatePending   = "pending"
	qrStateScanned   = "scanned"
	qrStateConfirmed = "confirmed"
	qrStateExpired   = "expired"
	qrStateFailed    = "failed"

	qrSessionTTLSeconds = int64(180)
	qrTicketTTLSeconds  = int64(300)
)

// AccountQR 二维码登录业务服务。
type AccountQR struct {
	client repository.AccountQRClient
	store  repository.AccountQRStore
	probe  repository.AccountProbe
}

// NewAccountQR 创建二维码登录业务服务。
func NewAccountQR(
	client repository.AccountQRClient,
	store repository.AccountQRStore,
	probe repository.AccountProbe,
) *AccountQR {
	return &AccountQR{client: client, store: store, probe: probe}
}

// Create 创建二维码登录会话。
func (s *AccountQR) Create(
	ctx core.Context,
	app, platform string,
) (*types.QRCode, string, error) {
	if strings.TrimSpace(app) == "" {
		return nil, "", apierrors.ErrorInvalidArgument("application context is required")
	}
	platform = strings.TrimSpace(platform)
	if platform == "" {
		return nil, "", apierrors.ErrorInvalidArgument("platform is required")
	}
	code, err := s.client.Create(ctx, platform)
	if err != nil {
		ctx.Logger().Warnw(
			"msg", "create QR session failed",
			"platform", platform,
			"err", err.Error(),
		)
		return nil, "", apierrors.ErrorInternalError("create QR session failed")
	}
	if code == nil {
		ctx.Logger().Warnw("msg", "create QR session returned empty result", "platform", platform)
		return nil, "", apierrors.ErrorInternalError("create QR session failed")
	}
	expiresAt := code.ExpiresAt
	if expiresAt <= time.Now().Unix() {
		return nil, "", apierrors.ErrorInternalError("QR session has expired")
	}
	ttlSeconds := expiresAt - time.Now().Unix()
	sessionID, err := randomToken(16)
	if err != nil {
		return nil, "", apierrors.ErrorInternalError("internal error")
	}
	session := &types.QRSession{
		ID:        sessionID,
		App:       app,
		Platform:  platform,
		Sign:      code.Sign,
		SeedToken: code.SeedToken,
		State:     qrStatePending,
		ExpiresAt: expiresAt,
	}
	if err := s.store.SaveSession(ctx, session, ttlSeconds); err != nil {
		ctx.Logger().Warnw("msg", "save QR session failed", "platform", platform, "err", err.Error())
		return nil, "", apierrors.ErrorInternalError("save QR session failed")
	}
	return code, sessionID, nil
}

// Status 查询二维码登录会话。
func (s *AccountQR) Status(
	ctx core.Context,
	app, sessionID string,
) (*types.QRStatus, error) {
	session, found, err := s.store.GetSession(ctx, app, sessionID)
	if err != nil {
		return nil, apierrors.ErrorInternalError("load QR session failed")
	}
	if !found {
		return nil, apierrors.ErrorNotFound("QR session")
	}
	if session.Ticket != "" {
		return &types.QRStatus{
			State: qrStateConfirmed, Credential: session.Ticket, AccountName: session.AccountName,
		}, nil
	}
	if session.ExpiresAt <= time.Now().Unix() {
		return &types.QRStatus{State: qrStateExpired}, nil
	}

	lk := ctx.Lock(
		"amei:"+app+":account:qr:lock:"+sessionID,
		lock.WithLockTimeout(20*time.Second),
		lock.WithLockAutoRenewal(),
	)
	ok, err := lk.TryAcquire()
	if err != nil {
		return nil, apierrors.ErrorInternalError("lock QR session failed")
	}
	if !ok {
		return &types.QRStatus{State: session.State}, nil
	}
	defer func() { _ = lk.Release() }()

	session, found, err = s.store.GetSession(ctx, app, sessionID)
	if err != nil {
		return nil, apierrors.ErrorInternalError("load QR session failed")
	}
	if !found {
		return nil, apierrors.ErrorNotFound("QR session")
	}
	if session.Ticket != "" {
		return &types.QRStatus{
			State: qrStateConfirmed, Credential: session.Ticket, AccountName: session.AccountName,
		}, nil
	}
	if session.ExpiresAt <= time.Now().Unix() {
		return &types.QRStatus{State: qrStateExpired}, nil
	}

	status, err := s.client.Poll(ctx, session.Platform, session.Sign, session.SeedToken)
	if err != nil {
		ctx.Logger().Warnw(
			"msg", "poll QR session failed",
			"platform", session.Platform,
			"sessionId", sessionID,
			"err", err.Error(),
		)
		session.State = qrStateFailed
		if err := s.saveSession(ctx, session, qrSessionTTLSeconds); err != nil {
			return nil, err
		}
		return &types.QRStatus{State: qrStateFailed}, nil
	}
	if status == nil {
		ctx.Logger().Warnw(
			"msg", "poll QR session returned empty result",
			"platform", session.Platform,
			"sessionId", sessionID,
		)
		session.State = qrStateFailed
		if err := s.saveSession(ctx, session, qrSessionTTLSeconds); err != nil {
			return nil, err
		}
		return &types.QRStatus{State: qrStateFailed}, nil
	}
	switch status.State {
	case qrStatePending, qrStateScanned:
		session.State = status.State
		if err := s.saveSession(ctx, session, qrSessionTTLSeconds); err != nil {
			return nil, err
		}
		return &types.QRStatus{State: status.State}, nil
	case qrStateExpired:
		session.State = qrStateExpired
		if err := s.saveSession(ctx, session, qrSessionTTLSeconds); err != nil {
			return nil, err
		}
		return &types.QRStatus{State: qrStateExpired}, nil
	case qrStateConfirmed:
		return s.confirm(ctx, app, session, status.Credential)
	default:
		session.State = qrStateFailed
		if err := s.saveSession(ctx, session, qrSessionTTLSeconds); err != nil {
			return nil, err
		}
		return &types.QRStatus{State: qrStateFailed}, nil
	}
}

// Consume 原子消费二维码登录 ticket。
func (s *AccountQR) Consume(
	ctx core.Context,
	app, platform, ticket string,
) (*types.QRTicket, error) {
	data, found, err := s.store.ConsumeTicket(ctx, app, ticket)
	if err != nil {
		return nil, apierrors.ErrorInternalError("read QR ticket failed")
	}
	if !found || data == nil || data.Platform != platform || data.ExpiresAt <= time.Now().Unix() {
		return nil, apierrors.ErrorInvalidArgument("QR ticket is invalid or expired")
	}
	s.expireConsumedSession(ctx, app, data.SessionID)
	return data, nil
}

func (s *AccountQR) expireConsumedSession(ctx core.Context, app, sessionID string) {
	if strings.TrimSpace(sessionID) == "" {
		return
	}
	session, found, err := s.store.GetSession(ctx, app, sessionID)
	if err != nil || !found {
		return
	}
	session.Ticket = ""
	session.State = qrStateExpired
	session.ExpiresAt = time.Now().Unix()
	if err := s.store.SaveSession(ctx, session, 30); err != nil {
		ctx.Logger().Warnw("msg", "expire consumed QR session failed", "err", err.Error())
	}
}

func (s *AccountQR) confirm(
	ctx core.Context,
	app string,
	session *types.QRSession,
	credential string,
) (*types.QRStatus, error) {
	token, err := s.client.Complete(ctx, session.Platform, session.SeedToken, credential)
	if err != nil {
		ctx.Logger().Warnw(
			"msg", "complete QR session failed",
			"platform", session.Platform,
			"sessionId", session.ID,
			"err", err.Error(),
		)
		session.State = qrStateFailed
		if err := s.saveSession(ctx, session, qrSessionTTLSeconds); err != nil {
			return nil, err
		}
		return &types.QRStatus{State: qrStateFailed}, nil
	}
	if strings.TrimSpace(token) == "" {
		ctx.Logger().Warnw(
			"msg", "complete QR session returned empty credential",
			"platform", session.Platform,
			"sessionId", session.ID,
		)
		session.State = qrStateFailed
		if err := s.saveSession(ctx, session, qrSessionTTLSeconds); err != nil {
			return nil, err
		}
		return &types.QRStatus{State: qrStateFailed}, nil
	}
	probe, err := s.probe.Probe(ctx, session.Platform, token)
	if err != nil {
		ctx.Logger().Warnw(
			"msg", "probe QR account failed",
			"platform", session.Platform,
			"sessionId", session.ID,
			"err", err.Error(),
		)
		session.State = qrStateFailed
		if err := s.saveSession(ctx, session, qrSessionTTLSeconds); err != nil {
			return nil, err
		}
		return &types.QRStatus{State: qrStateFailed}, nil
	}
	if probe == nil || !probe.Valid {
		reason := ""
		if probe != nil {
			reason = probe.Reason
		}
		ctx.Logger().Warnw(
			"msg", "probe QR account returned invalid session",
			"platform", session.Platform,
			"sessionId", session.ID,
			"reason", reason,
		)
		session.State = qrStateFailed
		if err := s.saveSession(ctx, session, qrSessionTTLSeconds); err != nil {
			return nil, err
		}
		return &types.QRStatus{State: qrStateFailed}, nil
	}
	ticket, err := randomToken(32)
	if err != nil {
		return nil, apierrors.ErrorInternalError("internal error")
	}
	data := &types.QRTicket{
		App:       app,
		Platform:  session.Platform,
		Token:     token,
		UserID:    probe.UserID,
		Name:      probe.Name,
		ExpiresAt: time.Now().Unix() + qrTicketTTLSeconds,
		SessionID: session.ID,
	}
	if err := s.store.SaveTicket(ctx, ticket, data, qrTicketTTLSeconds); err != nil {
		return nil, apierrors.ErrorInternalError("save QR ticket failed")
	}
	session.State = qrStateConfirmed
	session.Ticket = ticket
	session.AccountName = probe.Name
	if err := s.saveSession(ctx, session, qrSessionTTLSeconds); err != nil {
		_, _, _ = s.store.ConsumeTicket(ctx, app, ticket)
		return nil, err
	}
	return &types.QRStatus{
		State: qrStateConfirmed, Credential: ticket, AccountName: probe.Name,
	}, nil
}

func (s *AccountQR) saveSession(
	ctx core.Context,
	session *types.QRSession,
	ttlSeconds int64,
) error {
	if err := s.store.SaveSession(ctx, session, ttlSeconds); err != nil {
		return apierrors.ErrorInternalError("save QR session failed")
	}
	return nil
}

func randomToken(size int) (string, error) {
	data := make([]byte, size)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return hex.EncodeToString(data), nil
}
