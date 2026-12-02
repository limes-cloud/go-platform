package tieba

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	// 注册标准图片解码器。
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"mime/multipart"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
)

// ImageInput 待上传图片。
type ImageInput struct {
	Filename string
	Data     []byte
	Width    int
	Height   int
}

// UploadedImage 平台图片上传结果。
type UploadedImage struct {
	PicID  string
	Width  int
	Height int
}

// NewImage 校验图片格式并解析尺寸。
func NewImage(data []byte, filename string) (ImageInput, error) {
	if len(data) == 0 {
		return ImageInput{}, errors.New("image data is empty")
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return ImageInput{}, fmt.Errorf(
			"decode image dimensions, supported formats are JPEG, PNG and GIF: %w",
			err,
		)
	}
	return ImageInput{
		Filename: filepath.Base(filename),
		Data:     data,
		Width:    config.Width,
		Height:   config.Height,
	}, nil
}

// ImageFromFile 从本地文件读取待上传图片。
func ImageFromFile(path string) (ImageInput, error) {
	data, err := readFile(path)
	if err != nil {
		return ImageInput{}, err
	}
	return NewImage(data, path)
}

// UploadImages 依次上传多张图片。
func (c *Client) UploadImages(
	ctx context.Context,
	forum string,
	images []ImageInput,
) ([]UploadedImage, error) {
	uploaded := make([]UploadedImage, 0, len(images))
	for _, image := range images {
		result, err := c.UploadImage(ctx, forum, image)
		if err != nil {
			return nil, err
		}
		uploaded = append(uploaded, result)
	}
	return uploaded, nil
}

// UploadImage 分片上传单张图片。
func (c *Client) UploadImage(
	ctx context.Context,
	forum string,
	input ImageInput,
) (UploadedImage, error) {
	if len(input.Data) == 0 {
		return UploadedImage{}, errors.New("image data is empty")
	}
	if int64(len(input.Data)) > c.config.MaxImageSize {
		return UploadedImage{}, fmt.Errorf(
			"image exceeds maximum size of %d bytes",
			c.config.MaxImageSize,
		)
	}
	normalized, err := NewImage(input.Data, input.Filename)
	if err != nil {
		return UploadedImage{}, err
	}
	if input.Width > 0 && input.Height > 0 {
		normalized.Width = input.Width
		normalized.Height = input.Height
	}
	session, err := c.Session(ctx)
	if err != nil {
		return UploadedImage{}, err
	}

	sum := md5.Sum(normalized.Data)
	resourceID := strings.ToUpper(hex.EncodeToString(sum[:])) + strconv.Itoa(c.config.ChunkSize)
	totalChunks := (len(normalized.Data) + c.config.ChunkSize - 1) / c.config.ChunkSize
	var lastResponse map[string]json.RawMessage
	for chunk := 0; chunk < totalChunks; chunk++ {
		start := chunk * c.config.ChunkSize
		end := min(start+c.config.ChunkSize, len(normalized.Data))
		fields := c.commonParams(defaultClientVer, "tieba")
		fields.Set("alt", "json")
		fields.Set("chunkNo", strconv.Itoa(chunk+1))
		fields.Set("forum_name", strings.TrimSuffix(forum, "吧"))
		fields.Set("groupId", "1")
		fields.Set("height", strconv.Itoa(normalized.Height))
		fields.Set("isFinish", boolString(chunk == totalChunks-1))
		fields.Set("is_bjh", "0")
		fields.Set("pic_water_type", "0")
		fields.Set("resourceId", resourceID)
		fields.Set("saveOrigin", "0")
		fields.Set("size", strconv.Itoa(len(normalized.Data)))
		fields.Set("small_flow_fname", strings.TrimSuffix(forum, "吧"))
		fields.Set("width", strconv.Itoa(normalized.Width))
		signValues(fields)

		var response map[string]json.RawMessage
		if err := c.postMultipart(
			ctx,
			c.config.AppBaseURL+"/c/s/uploadPicture",
			fields,
			"chunk",
			"chunk",
			normalized.Data[start:end],
			session,
			&response,
		); err != nil {
			return UploadedImage{}, err
		}
		if err := responseError(response); err != nil {
			return UploadedImage{}, err
		}
		lastResponse = response
	}

	picID := firstString(lastResponse, "picId", "pic_id")
	if picID == "" {
		picID = nestedString(lastResponse, "info", "pic_id")
	}
	if picID == "" {
		picID = nestedString(lastResponse, "picInfo", "picId")
	}
	if picID == "" {
		return UploadedImage{}, errors.New("image upload succeeded without picId")
	}
	return UploadedImage{
		PicID:  picID,
		Width:  normalized.Width,
		Height: normalized.Height,
	}, nil
}

func (c *Client) postMultipart(
	ctx context.Context,
	endpoint string,
	fields url.Values,
	fileField string,
	filename string,
	fileBytes []byte,
	session *Session,
	target any,
) error {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, key := range sortedKeys(fields) {
		if err := writer.WriteField(key, fields.Get(key)); err != nil {
			return err
		}
	}
	part, err := writer.CreateFormFile(fileField, filename)
	if err != nil {
		return err
	}
	if _, err := part.Write(fileBytes); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return err
	}
	c.setHeaders(req)
	c.setUserIDHeader(req, session)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return c.doJSON(req, target)
}

func boolString(value bool) string {
	if value {
		return "1"
	}
	return "0"
}
