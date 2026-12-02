package tieba

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"net/url"
	"strings"
	"testing"

	"github.com/limes-cloud/amei/internal/types"
)

func TestSignValues(t *testing.T) {
	values := url.Values{
		"reverse":      {"1999"},
		"hello_cosmic": {"你好42"},
	}
	signValues(values)

	sum := md5.Sum([]byte("hello_cosmic=你好42reverse=1999" + appSalt))
	want := strings.ToUpper(hex.EncodeToString(sum[:]))
	if got := values.Get("sign"); got != want {
		t.Fatalf("sign = %q, want %q", got, want)
	}
}

func TestClassifyAPIError(t *testing.T) {
	tests := []struct {
		code string
		want types.ErrorCode
	}{
		{code: "230004", want: types.ErrorAuthRequired},
		{code: "230013", want: types.ErrorAccountRestricted},
		{code: "220034", want: types.ErrorRateLimited},
		{code: "220015", want: types.ErrorInvalidContent},
		{code: "999999", want: types.ErrorPlatformRejected},
	}
	for _, test := range tests {
		t.Run(test.code, func(t *testing.T) {
			err := classifyAPIError(test.code, "failure", false)
			var channelErr *types.ChannelError
			if !errors.As(err, &channelErr) {
				t.Fatalf("error type = %T, want *types.ChannelError", err)
			}
			if channelErr.Code != test.want {
				t.Fatalf("error code = %q, want %q", channelErr.Code, test.want)
			}
		})
	}
}

func TestClassifyAPIErrorAddsManualActionAndRetry(t *testing.T) {
	verificationErr := classifyAPIError("230013", "需要验证码", true)
	var verification *types.ChannelError
	if !errors.As(verificationErr, &verification) || verification.Action == nil {
		t.Fatalf("verification error = %v, want manual action", verificationErr)
	}

	rateErr := classifyAPIError("220034", "limited", false)
	var rate *types.ChannelError
	if !errors.As(rateErr, &rate) || rate.RetryAfterMS <= 0 {
		t.Fatalf("rate error = %v, want retry interval", rateErr)
	}
}
