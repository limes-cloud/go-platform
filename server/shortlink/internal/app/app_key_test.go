package app

import (
	"context"
	"testing"

	"github.com/limes-cloud/shortlink/internal/core"
)

func TestResolveApp(t *testing.T) {
	tests := []struct {
		name      string
		loginApp  string
		requested string
		want      string
		wantError bool
	}{
		{
			name:      "manager targets another app",
			loginApp:  "manager",
			requested: "psou",
			want:      "psou",
		},
		{
			name:     "manager defaults to manager",
			loginApp: "manager",
			want:     "manager",
		},
		{
			name:      "non-manager cannot override",
			loginApp:  "resource",
			requested: "psou",
			want:      "resource",
		},
		{
			name:      "missing login app",
			requested: "psou",
			wantError: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := core.MustContext(context.Background())
			ctx.SetAppKey(test.loginApp)
			got, err := resolveApp(ctx, test.requested)
			if test.wantError {
				if err == nil {
					t.Fatalf("resolveApp() error = nil, want error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Fatalf("resolveApp() = %q, want %q", got, test.want)
			}
		})
	}
}
