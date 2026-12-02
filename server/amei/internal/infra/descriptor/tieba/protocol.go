package tieba

import (
	"bytes"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/limes-cloud/amei/internal/types"
)

const appSalt = "tiebaclient!!!"

func signValues(values url.Values) {
	parts := make([]string, 0, len(values))
	for _, key := range sortedKeys(values) {
		if key == "sign" {
			continue
		}
		parts = append(parts, key+"="+values.Get(key))
	}
	sum := md5.Sum([]byte(strings.Join(parts, "") + appSalt))
	values.Set("sign", strings.ToUpper(hex.EncodeToString(sum[:])))
}

func sortedKeys(values url.Values) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func responseError(response map[string]json.RawMessage) error {
	code, _ := rawString(response["error_code"])
	if code == "" || code == "0" {
		return nil
	}
	message := firstString(response, "error_msg", "errmsg", "msg", "error")
	if message == "" {
		message = "unknown tieba error"
	}
	needVCode := nestedString(response, "info", "need_vcode") == "1"
	if needVCode && !strings.Contains(message, "验证码") {
		message += "，需要人工验证码"
	}
	return classifyAPIError(code, message, needVCode)
}

func classifyAPIError(code, message string, needVCode bool) error {
	errorCode := types.ErrorPlatformRejected
	switch code {
	case "230004", "230265":
		errorCode = types.ErrorAuthRequired
	case "220012", "220013", "224010", "4010", "230013", "230889":
		errorCode = types.ErrorAccountRestricted
	case "33", "34", "35", "37", "39", "220034", "220037", "230871":
		errorCode = types.ErrorRateLimited
	case "36", "41", "42", "43", "220015", "230020", "230903", "230962", "230963":
		errorCode = types.ErrorInvalidContent
	}
	if needVCode {
		errorCode = types.ErrorPlatformRejected
	}
	channelErr := &types.ChannelError{
		Code:              errorCode,
		PlatformCode:      types.PlatformBaidu,
		ChannelCode:       types.ChannelTieba,
		PlatformErrorCode: code,
		Message:           message,
	}
	if needVCode {
		channelErr.Action = &types.ManualAction{
			Type:    "verification",
			Message: "complete the Tieba verification challenge before retrying",
		}
	}
	if errorCode == types.ErrorRateLimited {
		channelErr.RetryAfterMS = 30_000
	}
	return channelErr
}

func firstString(values map[string]json.RawMessage, keys ...string) string {
	for _, key := range keys {
		if value, err := rawString(values[key]); err == nil && value != "" {
			return value
		}
	}
	return ""
}

func nestedString(values map[string]json.RawMessage, objectKey, fieldKey string) string {
	var object map[string]json.RawMessage
	if err := json.Unmarshal(values[objectKey], &object); err != nil {
		return ""
	}
	value, _ := rawString(object[fieldKey])
	return value
}

func rawString(raw json.RawMessage) (string, error) {
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return "", nil
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return text, nil
	}
	var number json.Number
	if err := json.Unmarshal(raw, &number); err == nil {
		return number.String(), nil
	}
	return "", fmt.Errorf("cannot convert %s to string", string(raw))
}

func safePreview(body []byte) string {
	const maxPreview = 500
	text := strings.TrimSpace(string(body))
	if len(text) > maxPreview {
		text = text[:maxPreview] + "..."
	}
	return text
}
