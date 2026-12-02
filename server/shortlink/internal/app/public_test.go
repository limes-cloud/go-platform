package app

import (
	"strings"
	"testing"

	"github.com/limes-cloud/shortlink/internal/domain/entity"
)

func TestRenderHTMLDocument(t *testing.T) {
	content := "<!doctype html><html><body>ok</body></html>"
	if got := renderHTML(content); got != content {
		t.Fatalf("document changed: %q", got)
	}
}

func TestRenderHTMLFragment(t *testing.T) {
	got := renderHTML("<div>hello</div>")
	if !strings.HasPrefix(got, "<!doctype html>") || !strings.Contains(got, "<div>hello</div>") {
		t.Fatalf("fragment output = %q", got)
	}
}

func TestIsFullHTMLDocumentWithComment(t *testing.T) {
	if !entity.IsFullHTMLDocument("<!-- comment -->\n<!doctype html><html></html>") {
		t.Fatal("expected full document")
	}
	if entity.IsFullHTMLDocument("<div>fragment</div>") {
		t.Fatal("fragment was recognized as document")
	}
}
