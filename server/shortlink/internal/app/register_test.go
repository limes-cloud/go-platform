package app

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-kratos/kratos/v2/transport/grpc"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

func TestRoutesRegistered(t *testing.T) {
	hs := khttp.NewServer()
	gs := grpc.NewServer()
	Register(hs, gs)

	want := map[string]bool{
		"GET /shortlink/admin/link":    false,
		"GET /shortlink/admin/links":   false,
		"POST /shortlink/admin/link":   false,
		"PUT /shortlink/admin/link":    false,
		"DELETE /shortlink/admin/link": false,
		"GET /shortlink/open/{code}":   false,
		"HEAD /shortlink/open/{code}":  false,
	}
	if err := hs.WalkRoute(func(info khttp.RouteInfo) error {
		key := info.Method + " " + info.Path
		if _, ok := want[key]; ok {
			want[key] = true
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for route, found := range want {
		if !found {
			t.Errorf("missing route %s", route)
		}
	}

	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recorder := httptest.NewRecorder()
	hs.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK || recorder.Body.String() != "ok\n" {
		t.Fatalf("healthz status=%d body=%q", recorder.Code, recorder.Body.String())
	}
}
