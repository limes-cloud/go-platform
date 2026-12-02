package middleware

import (
	"testing"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/limes-cloud/kratosx/config"
)

func TestPublicPath(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{path: "/shortlink/open", want: true},
		{path: "/shortlink/open/abc123", want: true},
		{path: "/shortlink/admin/links", want: false},
		{path: "/healthz", want: false},
	}
	for _, test := range tests {
		if got := isPublicPath(test.path); got != test.want {
			t.Errorf("isPublicPath(%q) = %v, want %v", test.path, got, test.want)
		}
	}
}

func TestSignatureUnavailable(t *testing.T) {
	if !signatureUnavailable(nil) {
		t.Fatal("nil signature must be unavailable")
	}
	var typedNil *signatureStub
	if !signatureUnavailable(typedNil) {
		t.Fatal("typed nil signature must be unavailable")
	}
	if signatureUnavailable(&signatureStub{}) {
		t.Fatal("initialized signature must be available")
	}
}

type signatureStub struct{}

func (*signatureStub) Generate([]byte) (int64, string, error) {
	return 0, "", nil
}

func (*signatureStub) Verify([]byte, string, int64) error {
	return nil
}

func (*signatureStub) IsWhitelist(string) bool {
	return false
}

func (*signatureStub) Server() middleware.Middleware {
	return nil
}

func (*signatureStub) Client(*config.Signature) middleware.Middleware {
	return nil
}
