package tieba

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strconv"

	"google.golang.org/protobuf/encoding/protowire"
)

type accountStatus struct {
	Blocked    bool
	BlockStat  int32
	HideStat   int32
	DaysToFree int32
}

func (c *Client) accountStatus(ctx context.Context) (accountStatus, error) {
	session, err := c.Session(ctx)
	if err != nil {
		return accountStatus{}, err
	}
	userID, err := strconv.ParseUint(session.UserID, 10, 64)
	if err != nil || userID == 0 {
		return accountStatus{}, errors.New("tieba login response is missing a valid user ID")
	}
	body, err := c.postAccountStatus(ctx, userID)
	if err != nil {
		return accountStatus{}, err
	}
	return parseAccountStatus(body)
}

func (c *Client) postAccountStatus(ctx context.Context, userID uint64) ([]byte, error) {
	payload := encodeAccountStatusRequest(userID)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {`form-data; name="data"; filename="file"`},
	})
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(payload); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	endpoint := c.config.AppBaseURL + "/c/u/user/profile?cmd=303012"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return nil, err
	}
	c.setHeaders(req)
	req.Header.Set("Accept", "application/x-protobuf")
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("x_bd_data_type", "protobuf")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tieba profile HTTP %d: %s", resp.StatusCode, safePreview(responseBody))
	}
	return responseBody, nil
}

func encodeAccountStatusRequest(userID uint64) []byte {
	common := protowire.AppendTag(nil, 1, protowire.VarintType)
	common = protowire.AppendVarint(common, 2)
	common = protowire.AppendTag(common, 2, protowire.BytesType)
	common = protowire.AppendString(common, defaultClientVer)

	data := protowire.AppendTag(nil, 1, protowire.VarintType)
	data = protowire.AppendVarint(data, userID)
	data = protowire.AppendTag(data, 2, protowire.VarintType)
	data = protowire.AppendVarint(data, 1)
	data = protowire.AppendTag(data, 9, protowire.BytesType)
	data = protowire.AppendBytes(data, common)
	data = protowire.AppendTag(data, 15, protowire.VarintType)
	data = protowire.AppendVarint(data, 1)

	payload := protowire.AppendTag(nil, 1, protowire.BytesType)
	return protowire.AppendBytes(payload, data)
}

func parseAccountStatus(body []byte) (accountStatus, error) {
	var status accountStatus
	var responseErr error
	for len(body) > 0 {
		number, wireType, tagLength := protowire.ConsumeTag(body)
		if tagLength < 0 {
			return accountStatus{}, fmt.Errorf(
				"decode tieba profile tag: %w",
				protowire.ParseError(tagLength),
			)
		}
		value := body[tagLength:]
		if number == 1 && wireType == protowire.BytesType {
			message, length := protowire.ConsumeBytes(value)
			if length < 0 {
				return accountStatus{}, protowire.ParseError(length)
			}
			if err := parseAccountStatusError(message); err != nil {
				responseErr = err
			}
			body = body[tagLength+length:]
			continue
		}
		if number == 2 && wireType == protowire.BytesType {
			message, length := protowire.ConsumeBytes(value)
			if length < 0 {
				return accountStatus{}, protowire.ParseError(length)
			}
			parsed, err := parseAccountStatusData(message)
			if err != nil {
				return accountStatus{}, err
			}
			status = parsed
			body = body[tagLength+length:]
			continue
		}
		length := protowire.ConsumeFieldValue(number, wireType, value)
		if length < 0 {
			return accountStatus{}, protowire.ParseError(length)
		}
		body = body[tagLength+length:]
	}
	if responseErr != nil {
		return accountStatus{}, responseErr
	}
	return status, nil
}

func parseAccountStatusError(body []byte) error {
	var code uint64
	var message string
	for len(body) > 0 {
		number, wireType, tagLength := protowire.ConsumeTag(body)
		if tagLength < 0 {
			return fmt.Errorf(
				"decode tieba profile error tag: %w",
				protowire.ParseError(tagLength),
			)
		}
		value := body[tagLength:]
		switch {
		case number == 1 && wireType == protowire.VarintType:
			parsed, length := protowire.ConsumeVarint(value)
			if length < 0 {
				return protowire.ParseError(length)
			}
			code = parsed
			body = body[tagLength+length:]
		case number == 2 && wireType == protowire.BytesType:
			parsed, length := protowire.ConsumeString(value)
			if length < 0 {
				return protowire.ParseError(length)
			}
			message = parsed
			body = body[tagLength+length:]
		default:
			length := protowire.ConsumeFieldValue(number, wireType, value)
			if length < 0 {
				return protowire.ParseError(length)
			}
			body = body[tagLength+length:]
		}
	}
	if code == 0 {
		return nil
	}
	return classifyAPIError(strconv.FormatUint(code, 10), message, false)
}

func parseAccountStatusData(body []byte) (accountStatus, error) {
	var status accountStatus
	for len(body) > 0 {
		number, wireType, tagLength := protowire.ConsumeTag(body)
		if tagLength < 0 {
			return accountStatus{}, fmt.Errorf(
				"decode tieba profile data tag: %w",
				protowire.ParseError(tagLength),
			)
		}
		value := body[tagLength:]
		if number == 2 && wireType == protowire.BytesType {
			message, length := protowire.ConsumeBytes(value)
			if length < 0 {
				return accountStatus{}, protowire.ParseError(length)
			}
			parsed, err := parseAccountAntiStatus(message)
			if err != nil {
				return accountStatus{}, err
			}
			status = parsed
			body = body[tagLength+length:]
			continue
		}
		length := protowire.ConsumeFieldValue(number, wireType, value)
		if length < 0 {
			return accountStatus{}, protowire.ParseError(length)
		}
		body = body[tagLength+length:]
	}
	return status, nil
}

func parseAccountAntiStatus(body []byte) (accountStatus, error) {
	var status accountStatus
	for len(body) > 0 {
		number, wireType, tagLength := protowire.ConsumeTag(body)
		if tagLength < 0 {
			return accountStatus{}, fmt.Errorf(
				"decode tieba anti status tag: %w",
				protowire.ParseError(tagLength),
			)
		}
		if wireType != protowire.VarintType {
			length := protowire.ConsumeFieldValue(number, wireType, body[tagLength:])
			if length < 0 {
				return accountStatus{}, protowire.ParseError(length)
			}
			body = body[tagLength+length:]
			continue
		}
		value, length := protowire.ConsumeVarint(body[tagLength:])
		if length < 0 {
			return accountStatus{}, protowire.ParseError(length)
		}
		switch number {
		case 6:
			status.BlockStat = int32(value)
		case 7:
			status.HideStat = int32(value)
		case 9:
			status.DaysToFree = int32(value)
		}
		body = body[tagLength+length:]
	}
	status.Blocked = status.BlockStat != 0 && status.HideStat != 0 && status.DaysToFree > 30
	return status, nil
}
