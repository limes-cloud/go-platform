package tieba

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// ThreadRequest 文字主题发布请求。
type ThreadRequest struct {
	Forum   string
	Title   string
	Content string
}

// ThreadWithImagesRequest 图文主题发布请求。
type ThreadWithImagesRequest struct {
	ThreadRequest
	Images []ImageInput
}

// ThreadResult 主题发布结果。
type ThreadResult struct {
	TID string
	PID string
	URL string
}

// PublishThread 发布文字主题。
func (c *Client) PublishThread(
	ctx context.Context,
	request ThreadRequest,
) (*ThreadResult, error) {
	forum := strings.TrimSuffix(strings.TrimSpace(request.Forum), "吧")
	title := strings.TrimSpace(request.Title)
	content := strings.TrimSpace(request.Content)
	if err := validateThreadInput(forum, title, content); err != nil {
		return nil, err
	}

	fid, err := c.ForumID(ctx, forum)
	if err != nil {
		return nil, err
	}
	session, err := c.Session(ctx)
	if err != nil {
		return nil, err
	}

	fields := c.commonParams(defaultPostVersion, "1021636m")
	fields.Set("subapp_type", "mini")
	fields.Set("content", content)
	fields.Set("kw", forum)
	fields.Set("fid", fid)
	fields.Set("title", title)
	fields.Set("is_hide", "0")
	fields.Set("is_ntitle", "1")
	fields.Set("is_feedback", "0")
	fields.Set("reply_uid", "null")
	fields.Set("takephoto_num", "0")
	fields.Set("z_id", "")
	fields.Set("name_show", "")
	fields.Set("entrance_type", "1")
	fields.Set("vcode_tag", "12")
	fields.Set("new_vcode", "1")
	fields.Set("anonymous", "1")
	fields.Set("call_from", "2")
	fields.Set("can_no_forum", "0")
	fields.Set("cuid_gid", "")
	fields.Set("tbs", session.TBS)
	fields.Set("stoken", c.profile.STOKEN)
	signValues(fields)

	var response map[string]json.RawMessage
	if err := c.postFormWithSession(
		ctx,
		c.config.AppBaseURL+"/c/c/thread/add",
		fields,
		session,
		&response,
	); err != nil {
		return nil, err
	}
	if err := responseError(response); err != nil {
		return nil, err
	}
	tid := firstString(response, "tid")
	pid := firstString(response, "pid")
	if tid == "" {
		return nil, errors.New("tieba publish response succeeded without tid")
	}
	return &ThreadResult{
		TID: tid,
		PID: pid,
		URL: fmt.Sprintf("https://tieba.baidu.com/p/%s", tid),
	}, nil
}

func validateThreadInput(forum, title, content string) error {
	if forum == "" {
		return errors.New("forum is required")
	}
	if title == "" {
		return errors.New("title is required")
	}
	if len([]rune(title)) > MaxTitleLength {
		return fmt.Errorf("title exceeds %d characters", MaxTitleLength)
	}
	if content == "" {
		return errors.New("content is required")
	}
	if len([]rune(content)) > MaxBodyLength {
		return fmt.Errorf("content exceeds %d characters", MaxBodyLength)
	}
	return nil
}

// PublishThreadWithImages 上传图片并发布图文主题。
func (c *Client) PublishThreadWithImages(
	ctx context.Context,
	request ThreadWithImagesRequest,
) (*ThreadResult, error) {
	forum := strings.TrimSuffix(strings.TrimSpace(request.Forum), "吧")
	title := strings.TrimSpace(request.Title)
	content := strings.TrimSpace(request.Content)
	if err := validateThreadInput(forum, title, content); err != nil {
		return nil, err
	}
	uploaded, err := c.UploadImages(ctx, request.Forum, request.Images)
	if err != nil {
		return nil, err
	}
	content = appendImageMarkers(content, uploaded)
	if len([]rune(content)) > MaxBodyLength {
		return nil, fmt.Errorf("content with image markers exceeds %d characters", MaxBodyLength)
	}
	return c.PublishThread(ctx, ThreadRequest{
		Forum:   forum,
		Title:   title,
		Content: content,
	})
}

func appendImageMarkers(content string, images []UploadedImage) string {
	var builder strings.Builder
	builder.WriteString(content)
	for _, image := range images {
		builder.WriteString("\n#(pic,")
		builder.WriteString(image.PicID)
		builder.WriteByte(',')
		builder.WriteString(strconv.Itoa(image.Width))
		builder.WriteByte(',')
		builder.WriteString(strconv.Itoa(image.Height))
		builder.WriteString(")")
	}
	return builder.String()
}

func (c *Client) postFormWithSession(
	ctx context.Context,
	endpoint string,
	fields url.Values,
	session *Session,
	target any,
) error {
	req, err := newFormRequest(ctx, endpoint, fields)
	if err != nil {
		return err
	}
	c.setHeaders(req)
	c.setUserIDHeader(req, session)
	return c.doJSON(req, target)
}
