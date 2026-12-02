package tieba

import (
	"context"
	"net/url"
	"testing"
)

func TestValidateAssetDownloadURL(t *testing.T) {
	tests := []struct {
		name    string
		rawURL  string
		wantErr bool
	}{
		{name: "public HTTPS", rawURL: "https://1.1.1.1/image.png"},
		{name: "HTTP rejected", rawURL: "http://1.1.1.1/image.png", wantErr: true},
		{name: "loopback rejected", rawURL: "https://127.0.0.1/image.png", wantErr: true},
		{name: "metadata rejected", rawURL: "https://169.254.169.254/latest/meta-data", wantErr: true},
		{name: "credentials rejected", rawURL: "https://user:pass@1.1.1.1/image.png", wantErr: true},
		{name: "alternate port rejected", rawURL: "https://1.1.1.1:8443/image.png", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			target, err := url.Parse(test.rawURL)
			if err != nil {
				t.Fatal(err)
			}
			err = validateAssetDownloadURL(context.Background(), target)
			if test.wantErr && err == nil {
				t.Fatal("expected validation error")
			}
			if !test.wantErr && err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}
