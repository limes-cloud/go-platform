package service

import (
	"errors"
	"testing"
	"time"

	apierrors "github.com/limes-cloud/amei/api/errors"
	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/types"
)

type accountQRStoreStub struct {
	sessions map[string]*types.QRSession
	tickets  map[string]*types.QRTicket
	saveErr  error
}

func (s *accountQRStoreStub) SaveSession(
	_ core.Context,
	session *types.QRSession,
	_ int64,
) error {
	if s.saveErr != nil {
		return s.saveErr
	}
	s.sessions[session.ID] = session
	return nil
}

func (s *accountQRStoreStub) GetSession(
	_ core.Context,
	_ string,
	sessionID string,
) (*types.QRSession, bool, error) {
	item, ok := s.sessions[sessionID]
	return item, ok, nil
}

func (s *accountQRStoreStub) SaveTicket(
	_ core.Context,
	ticket string,
	data *types.QRTicket,
	_ int64,
) error {
	s.tickets[ticket] = data
	return nil
}

func (s *accountQRStoreStub) ConsumeTicket(
	_ core.Context,
	_ string,
	ticket string,
) (*types.QRTicket, bool, error) {
	item, ok := s.tickets[ticket]
	delete(s.tickets, ticket)
	return item, ok, nil
}

func TestAccountQRConsumeInvalidatesSessionTicket(t *testing.T) {
	expiresAt := time.Now().Add(time.Minute).Unix()
	store := &accountQRStoreStub{
		sessions: map[string]*types.QRSession{
			"session": {
				ID: "session", App: "amei", Platform: "baidu",
				State: qrStateConfirmed, Ticket: "ticket", ExpiresAt: expiresAt,
			},
		},
		tickets: map[string]*types.QRTicket{
			"ticket": {
				App: "amei", Platform: "baidu", Token: "token", ExpiresAt: expiresAt, SessionID: "session",
			},
		},
	}
	srv := NewAccountQR(nil, store, nil)
	if _, err := srv.Consume(core.Context{}, "amei", "baidu", "ticket"); err != nil {
		t.Fatal(err)
	}
	session := store.sessions["session"]
	if session.Ticket != "" || session.State != qrStateExpired {
		t.Fatalf("consumed session was not invalidated: %+v", session)
	}
}

func TestAccountQRSaveSessionReturnsPBError(t *testing.T) {
	store := &accountQRStoreStub{
		sessions: make(map[string]*types.QRSession),
		tickets:  make(map[string]*types.QRTicket),
		saveErr:  errors.New("redis unavailable"),
	}
	srv := NewAccountQR(nil, store, nil)
	session := &types.QRSession{
		ID: "session", App: "amei", Platform: "baidu", State: qrStatePending,
	}
	err := srv.saveSession(core.Context{}, session, qrSessionTTLSeconds)
	if !apierrors.IsInternalError(err) {
		t.Fatalf("saveSession() error = %v, want PB internal error", err)
	}
}
