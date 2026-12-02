package tieba

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/types"
	"google.golang.org/protobuf/encoding/protowire"
)

func TestPublishThreadWithImages(t *testing.T) {
	var uploaded bool
	var published bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/c/s/login":
			writeJSON(t, w, map[string]any{
				"error_code": "0",
				"user":       map[string]string{"id": "42"},
				"anti":       map[string]string{"tbs": "test-tbs"},
			})
		case "/f/commit/share/fnameShareApi":
			writeJSON(t, w, map[string]any{
				"no":   0,
				"data": map[string]string{"fid": "155829"},
			})
		case "/c/s/uploadPicture":
			uploaded = true
			if r.Header.Get("client_user_token") != "42" {
				t.Errorf("client_user_token = %q", r.Header.Get("client_user_token"))
			}
			if err := r.ParseMultipartForm(2 << 20); err != nil {
				t.Errorf("ParseMultipartForm() error = %v", err)
			}
			if r.FormValue("sign") == "" {
				t.Error("upload request is missing sign")
			}
			if r.FormValue("width") != "2" || r.FormValue("height") != "2" {
				t.Errorf("unexpected image dimensions: %sx%s", r.FormValue("width"), r.FormValue("height"))
			}
			file, _, err := r.FormFile("chunk")
			if err != nil {
				t.Errorf("FormFile() error = %v", err)
			} else {
				_ = file.Close()
			}
			writeJSON(t, w, map[string]any{
				"error_code": "0",
				"picId":      "picture-1",
			})
		case "/c/c/thread/add":
			published = true
			if r.Header.Get("client_user_token") != "42" {
				t.Errorf("client_user_token = %q", r.Header.Get("client_user_token"))
			}
			if err := r.ParseForm(); err != nil {
				t.Errorf("ParseForm() error = %v", err)
			}
			if r.Form.Get("tbs") != "test-tbs" {
				t.Errorf("tbs = %q", r.Form.Get("tbs"))
			}
			if !strings.Contains(r.Form.Get("content"), "#(pic,picture-1,2,2)") {
				t.Errorf("content = %q", r.Form.Get("content"))
			}
			writeJSON(t, w, map[string]any{
				"error_code": "0",
				"tid":        "123",
				"pid":        "456",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewClient(
		"BDUSS=test-bduss; STOKEN=test-stoken",
		WithBaseURLs(server.URL, server.URL),
		WithUploadLimits(64, 1<<20),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	imageData := testPNG(t)
	result, err := client.PublishThreadWithImages(context.Background(), ThreadWithImagesRequest{
		ThreadRequest: ThreadRequest{
			Forum:   "Python吧",
			Title:   "测试标题",
			Content: "测试正文",
		},
		Images: []ImageInput{{Filename: "test.png", Data: imageData}},
	})
	if err != nil {
		t.Fatalf("PublishThreadWithImages() error = %v", err)
	}
	if !uploaded || !published {
		t.Fatalf("uploaded=%t published=%t", uploaded, published)
	}
	if result.TID != "123" || result.PID != "456" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if result.URL != "https://tieba.baidu.com/p/123" {
		t.Fatalf("url = %q", result.URL)
	}
}

func TestAdapterRejectsVideo(t *testing.T) {
	adapter := NewAdapter()
	_, err := adapter.Publish(core.MustContext(context.Background()), types.PublishRequest{
		Content: types.Content{Type: types.ContentTypeVideo},
	})
	var channelErr *types.ChannelError
	if !errors.As(err, &channelErr) {
		t.Fatalf("error type = %T, want *types.ChannelError", err)
	}
	if channelErr.Code != types.ErrorUnsupportedCapability {
		t.Fatalf("error code = %q", channelErr.Code)
	}
}

func TestAdapterCheckAccountDetectsPermanentBlock(t *testing.T) {
	var profileCalled bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/c/s/login":
			writeJSON(t, w, map[string]any{
				"error_code": "0",
				"user":       map[string]string{"id": "42"},
				"anti":       map[string]string{"tbs": "test-tbs"},
			})
		case "/c/u/user/profile":
			profileCalled = true
			if r.URL.Query().Get("cmd") != "303012" {
				t.Errorf("cmd = %q, want 303012", r.URL.Query().Get("cmd"))
			}
			if r.Header.Get("x_bd_data_type") != "protobuf" {
				t.Errorf("x_bd_data_type = %q", r.Header.Get("x_bd_data_type"))
			}
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Errorf("ParseMultipartForm() error = %v", err)
			} else {
				file, _, err := r.FormFile("data")
				if err != nil {
					t.Errorf("FormFile() error = %v", err)
				} else {
					_ = file.Close()
				}
			}
			w.Header().Set("Content-Type", "application/x-protobuf")
			if _, err := w.Write(encodeAccountStatusResponse(1, 1, 31)); err != nil {
				t.Errorf("Write() error = %v", err)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	adapter := NewAdapter(WithBaseURLs(server.URL, server.URL))
	session, err := adapter.CheckAccount(
		core.MustContext(context.Background()),
		types.Account{Ref: "1", Credential: "BDUSS=test-bduss", AuthType: "cookie"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !profileCalled {
		t.Fatal("profile endpoint was not called")
	}
	if session.Status != types.SessionStatusBlocked || session.Reason == "" {
		t.Fatalf("unexpected session: %+v", session)
	}
}

func TestUploadImageStopsOnChunkError(t *testing.T) {
	var uploadCalls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/c/s/login":
			writeJSON(t, w, map[string]any{
				"error_code": "0",
				"user":       map[string]string{"id": "42"},
				"anti":       map[string]string{"tbs": "test-tbs"},
			})
		case "/c/s/uploadPicture":
			uploadCalls++
			writeJSON(t, w, map[string]any{
				"error_code": "230013",
				"error_msg":  "restricted",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, err := NewClient(
		"BDUSS=test-bduss",
		WithBaseURLs(server.URL, server.URL),
		WithUploadLimits(16, 1<<20),
	)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.UploadImage(
		context.Background(),
		"Python",
		ImageInput{Filename: "test.png", Data: testPNG(t)},
	)
	var channelErr *types.ChannelError
	if !errors.As(err, &channelErr) || channelErr.Code != types.ErrorAccountRestricted {
		t.Fatalf("upload error = %v", err)
	}
	if uploadCalls != 1 {
		t.Fatalf("upload calls = %d, want 1", uploadCalls)
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Errorf("Encode() error = %v", err)
	}
}

func encodeAccountStatusResponse(blockStat, hideStat, daysToFree int32) []byte {
	anti := protowire.AppendTag(nil, 6, protowire.VarintType)
	anti = protowire.AppendVarint(anti, uint64(blockStat))
	anti = protowire.AppendTag(anti, 7, protowire.VarintType)
	anti = protowire.AppendVarint(anti, uint64(hideStat))
	anti = protowire.AppendTag(anti, 9, protowire.VarintType)
	anti = protowire.AppendVarint(anti, uint64(daysToFree))

	data := protowire.AppendTag(nil, 2, protowire.BytesType)
	data = protowire.AppendBytes(data, anti)

	response := protowire.AppendTag(nil, 2, protowire.BytesType)
	return protowire.AppendBytes(response, data)
}

func testPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	img.Set(1, 0, color.RGBA{G: 255, A: 255})
	img.Set(0, 1, color.RGBA{B: 255, A: 255})
	img.Set(1, 1, color.RGBA{R: 255, G: 255, A: 255})
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatalf("png.Encode() error = %v", err)
	}
	return buffer.Bytes()
}
