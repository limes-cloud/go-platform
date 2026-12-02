package service

import (
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	mysqldriver "github.com/go-sql-driver/mysql"
	xhtml "golang.org/x/net/html"
	"gorm.io/gorm"

	apierrors "github.com/limes-cloud/shortlink/api/errors"
	"github.com/limes-cloud/shortlink/internal/core"
	"github.com/limes-cloud/shortlink/internal/domain/entity"
	"github.com/limes-cloud/shortlink/internal/domain/repository"
	"github.com/limes-cloud/shortlink/internal/types"
)

const (
	generatedCodeLength = 8
	maxCodeLength       = 64
	maxRedirectBytes    = 2048
	maxHTMLBytes        = 1024 * 1024
	maxTitleRunes       = 200
	maxRemarkBytes      = 512
	defaultCacheTTL     = 10 * time.Minute
	codeAlphabet        = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

var (
	validCodePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	reservedCodes    = map[string]struct{}{
		"admin":     {},
		"api":       {},
		"healthz":   {},
		"metrics":   {},
		"readyz":    {},
		"shortlink": {},
	}
)

// Link 短链领域服务。
type Link struct {
	repo          repository.Link
	cache         repository.LinkCache
	publicBaseURL string
}

// NewLink 初始化短链领域服务。
func NewLink(repo repository.Link, cache repository.LinkCache, publicBaseURL string) *Link {
	return &Link{
		repo:          repo,
		cache:         cache,
		publicBaseURL: strings.TrimRight(strings.TrimSpace(publicBaseURL), "/"),
	}
}

// GetLink 获取应用下的短链详情。
func (s *Link) GetLink(ctx core.Context, app string, id uint32) (*entity.Link, error) {
	if app == "" {
		return nil, apierrors.ParamsError("缺少应用标识")
	}
	item, err := s.repo.GetLink(ctx, app, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apierrors.ShortlinkNotFoundError()
	}
	if err != nil {
		ctx.Logger().Warnw("msg", "get shortlink error", "id", id, "err", err.Error())
		return nil, apierrors.GetError()
	}
	return item, nil
}

// ListLink 获取应用下的短链列表。
func (s *Link) ListLink(
	ctx core.Context, app string, req *types.ListLinkRequest,
) ([]*entity.Link, uint32, error) {
	if app == "" {
		return nil, 0, apierrors.ParamsError("缺少应用标识")
	}
	if req == nil {
		return nil, 0, apierrors.ParamsError("缺少分页参数")
	}
	if req.Search.OrderBy == nil {
		orderBy := "updated_at"
		req.Search.OrderBy = &orderBy
	}
	if req.Search.Order == nil {
		order := "desc"
		req.Search.Order = &order
	}
	if req.Kind != nil {
		kind, err := normalizeKind(*req.Kind)
		if err != nil {
			return nil, 0, err
		}
		req.Kind = &kind
	}
	if req.Status != nil && !validStatus(*req.Status) {
		return nil, 0, apierrors.ParamsError("状态只能是 0 或 1")
	}
	req.Keyword = strings.TrimSpace(req.Keyword)
	list, total, err := s.repo.ListLink(ctx, app, req)
	if err != nil {
		ctx.Logger().Warnw("msg", "list shortlink error", "err", err.Error())
		return nil, 0, apierrors.ListError()
	}
	return list, total, nil
}

// CreateLink 创建短链。
func (s *Link) CreateLink(
	ctx core.Context, app string, req *types.CreateLinkRequest,
) (*entity.Link, error) {
	if app == "" {
		return nil, apierrors.ParamsError("缺少应用标识")
	}
	if req == nil {
		return nil, apierrors.ParamsError("缺少请求参数")
	}
	kind, err := normalizeKind(req.Kind)
	if err != nil {
		return nil, err
	}
	content, err := normalizeContent(kind, req.Content)
	if err != nil {
		return nil, err
	}
	status := entity.LinkStatusEnabled
	if req.Status != nil {
		if !validStatus(*req.Status) {
			return nil, apierrors.ParamsError("状态只能是 0 或 1")
		}
		status = *req.Status
	}
	remark := strings.TrimSpace(req.Remark)
	if len(remark) > maxRemarkBytes {
		return nil, apierrors.ParamsError("备注不能超过 512 字节")
	}

	customCode := strings.TrimSpace(req.Code)
	attempts := 1
	if customCode == "" {
		attempts = 5
	}
	for i := 0; i < attempts; i++ {
		code := customCode
		if code == "" {
			code, err = generateCode()
			if err != nil {
				ctx.Logger().Errorw("msg", "generate shortlink code error", "err", err.Error())
				return nil, apierrors.CreateError("生成短码失败")
			}
		}
		code, err = normalizeCode(code)
		if err != nil {
			return nil, err
		}
		title := normalizeTitle(req.Title)
		if title == "" {
			title = contentTitle(kind, content)
		}
		if title == "" {
			title = code
		}

		item := &entity.Link{
			App:     app,
			Code:    code,
			Kind:    kind,
			Title:   title,
			Remark:  remark,
			Content: content,
			Status:  status,
		}
		s.deleteCache(ctx, code)
		if _, err = s.repo.CreateLink(ctx, app, item); err != nil {
			if isDuplicateError(err) && customCode == "" {
				continue
			}
			if isDuplicateError(err) {
				return nil, apierrors.ShortlinkDuplicateError()
			}
			ctx.Logger().Warnw(
				"msg", "create shortlink error",
				"code", code,
				"kind", kind,
				"err", err.Error(),
			)
			return nil, apierrors.CreateError()
		}
		s.writeCache(ctx, item)
		return item, nil
	}
	return nil, apierrors.ShortlinkDuplicateError("自动生成短码冲突")
}

// UpdateLink 更新短链。
func (s *Link) UpdateLink(
	ctx core.Context, app string, req *types.UpdateLinkRequest,
) (*entity.Link, error) {
	if app == "" {
		return nil, apierrors.ParamsError("缺少应用标识")
	}
	if req == nil || req.ID == 0 {
		return nil, apierrors.ParamsError("缺少短链 id")
	}
	current, err := s.repo.GetLink(ctx, app, req.ID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apierrors.ShortlinkNotFoundError()
	}
	if err != nil {
		ctx.Logger().Warnw("msg", "get shortlink before update error", "id", req.ID, "err", err.Error())
		return nil, apierrors.GetError()
	}

	content, err := normalizeContent(current.Kind, req.Content)
	if err != nil {
		return nil, err
	}
	status := current.Status
	if req.Status != nil {
		if !validStatus(*req.Status) {
			return nil, apierrors.ParamsError("状态只能是 0 或 1")
		}
		status = *req.Status
	}
	title := normalizeTitle(req.Title)
	if title == "" {
		title = contentTitle(current.Kind, content)
	}
	if title == "" {
		title = current.Code
	}
	remark := strings.TrimSpace(req.Remark)
	if len(remark) > maxRemarkBytes {
		return nil, apierrors.ParamsError("备注不能超过 512 字节")
	}

	current.Content = content
	current.Title = title
	current.Remark = remark
	current.Status = status

	s.deleteCache(ctx, current.Code)
	if err := s.repo.UpdateLink(ctx, app, current); err != nil {
		ctx.Logger().Warnw("msg", "update shortlink error", "id", req.ID, "err", err.Error())
		return nil, apierrors.UpdateError()
	}
	updated, err := s.repo.GetLink(ctx, app, req.ID)
	if err != nil {
		ctx.Logger().Warnw("msg", "reload updated shortlink error", "id", req.ID, "err", err.Error())
		return current, nil
	}
	s.writeCache(ctx, updated)
	return updated, nil
}

// DeleteLink 删除短链。
func (s *Link) DeleteLink(ctx core.Context, app string, id uint32) error {
	if app == "" {
		return apierrors.ParamsError("缺少应用标识")
	}
	current, err := s.repo.GetLink(ctx, app, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apierrors.ShortlinkNotFoundError()
	}
	if err != nil {
		ctx.Logger().Warnw("msg", "get shortlink before delete error", "id", id, "err", err.Error())
		return apierrors.GetError()
	}
	s.deleteCache(ctx, current.Code)
	if err := s.repo.DeleteLink(ctx, app, id); err != nil {
		ctx.Logger().Warnw("msg", "delete shortlink error", "id", id, "err", err.Error())
		return apierrors.DeleteError()
	}
	s.deleteCache(ctx, current.Code)
	return nil
}

// ResolveLink 解析公共短码，优先读取 Redis。
func (s *Link) ResolveLink(ctx core.Context, code string) (*entity.Link, error) {
	normalized, err := normalizeCode(strings.TrimSpace(code))
	if err != nil {
		return nil, apierrors.ShortlinkNotFoundError()
	}
	if s.cache != nil {
		item, hit, cacheErr := s.cache.GetLinkCache(ctx, normalized)
		if cacheErr != nil {
			ctx.Logger().Warnw("msg", "get shortlink cache error", "code", normalized, "err", cacheErr.Error())
		} else if hit {
			return item, nil
		}
	}

	item, err := s.repo.GetLinkByCode(ctx, normalized)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apierrors.ShortlinkNotFoundError()
	}
	if err != nil {
		ctx.Logger().Warnw("msg", "resolve shortlink error", "code", normalized, "err", err.Error())
		return nil, apierrors.SystemError("短链解析失败")
	}
	if !item.IsEnabled() {
		return nil, apierrors.ShortlinkNotFoundError()
	}
	if s.cache != nil {
		ttl := s.cacheTTL(ctx)
		if err := s.cache.SetLinkCacheIfAbsent(ctx, item, ttl); err != nil {
			ctx.Logger().Warnw("msg", "fill shortlink cache error", "code", normalized, "err", err.Error())
		}
	}
	return item, nil
}

// PublicURL 返回短链可访问地址。
func (s *Link) PublicURL(code string) string {
	base := strings.TrimRight(strings.TrimSpace(s.publicBaseURL), "/")
	if base == "" {
		base = "https://dzurl.com"
	}
	return base + "/" + url.PathEscape(code)
}

func (s *Link) cacheTTL(ctx core.Context) time.Duration {
	if ctx.Config() != nil && ctx.Config().Cache.OpenTTL > 0 {
		return ctx.Config().Cache.OpenTTL
	}
	return defaultCacheTTL
}

func (s *Link) writeCache(ctx core.Context, item *entity.Link) {
	if s.cache == nil || !item.IsEnabled() {
		s.deleteCache(ctx, item.Code)
		return
	}
	if err := s.cache.SetLinkCache(ctx, item, s.cacheTTL(ctx)); err != nil {
		ctx.Logger().Warnw("msg", "write shortlink cache error", "code", item.Code, "err", err.Error())
	}
}

func (s *Link) deleteCache(ctx core.Context, code string) {
	if s.cache == nil || code == "" {
		return
	}
	if err := s.cache.DeleteLinkCache(ctx, code); err != nil {
		ctx.Logger().Warnw("msg", "delete shortlink cache error", "code", code, "err", err.Error())
	}
}

func normalizeKind(raw string) (string, error) {
	kind := strings.ToLower(strings.TrimSpace(raw))
	if kind != entity.LinkKindRedirect && kind != entity.LinkKindHTML {
		return "", apierrors.ShortlinkKindInvalidError()
	}
	return kind, nil
}

func normalizeCode(raw string) (string, error) {
	code := strings.TrimSpace(raw)
	if len(code) == 0 || len(code) > maxCodeLength || !validCodePattern.MatchString(code) {
		return "", apierrors.ShortlinkCodeInvalidError()
	}
	if _, reserved := reservedCodes[strings.ToLower(code)]; reserved {
		return "", apierrors.ShortlinkCodeInvalidError("保留短码不能使用")
	}
	return code, nil
}

func normalizeContent(kind, raw string) (string, error) {
	content := strings.TrimSpace(raw)
	if content == "" {
		return "", apierrors.ShortlinkContentInvalidError("内容不能为空")
	}
	switch kind {
	case entity.LinkKindRedirect:
		if len(content) > maxRedirectBytes {
			return "", apierrors.ShortlinkUrlInvalidError("目标 URL 不能超过 2048 字节")
		}
		parsed, err := url.Parse(content)
		if err != nil || parsed.Host == "" ||
			(parsed.Scheme != "http" && parsed.Scheme != "https") ||
			parsed.User != nil {
			return "", apierrors.ShortlinkUrlInvalidError()
		}
		for _, item := range content {
			if item < 0x20 || item == 0x7f {
				return "", apierrors.ShortlinkUrlInvalidError("目标 URL 包含控制字符")
			}
		}
		return content, nil
	case entity.LinkKindHTML:
		if len(content) > maxHTMLBytes {
			return "", apierrors.ShortlinkContentInvalidError("HTML 不能超过 1 MiB")
		}
		return content, nil
	default:
		return "", apierrors.ShortlinkKindInvalidError()
	}
}

func generateCode() (string, error) {
	result := make([]byte, generatedCodeLength)
	random := make([]byte, generatedCodeLength)
	for i := range result {
		for {
			if _, err := rand.Read(random[i : i+1]); err != nil {
				return "", err
			}
			if int(random[i]) < 248 {
				result[i] = codeAlphabet[int(random[i])%len(codeAlphabet)]
				break
			}
		}
	}
	return string(result), nil
}

func validStatus(status uint8) bool {
	return status == entity.LinkStatusEnabled || status == entity.LinkStatusDisabled
}

func isDuplicateError(err error) bool {
	var mysqlErr *mysqldriver.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

func normalizeTitle(raw string) string {
	title := strings.Join(strings.Fields(strings.TrimSpace(raw)), " ")
	runes := []rune(title)
	if len(runes) > maxTitleRunes {
		title = string(runes[:maxTitleRunes])
	}
	return title
}

func contentTitle(kind, content string) string {
	if kind != entity.LinkKindHTML {
		return ""
	}
	root, err := xhtml.Parse(strings.NewReader(content))
	if err != nil {
		return ""
	}
	var walk func(*xhtml.Node) string
	walk = func(node *xhtml.Node) string {
		if node.Type == xhtml.ElementNode && strings.EqualFold(node.Data, "title") {
			var builder strings.Builder
			for child := node.FirstChild; child != nil; child = child.NextSibling {
				if child.Type == xhtml.TextNode {
					builder.WriteString(child.Data)
				}
			}
			return normalizeTitle(builder.String())
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if result := walk(child); result != "" {
				return result
			}
		}
		return ""
	}
	return walk(root)
}

// ValidateGeneratedCodeLength 用于单元测试和诊断。
func ValidateGeneratedCodeLength(code string) error {
	if utf8.RuneCountInString(code) != generatedCodeLength || !validCodePattern.MatchString(code) {
		return fmt.Errorf("invalid generated code %q", code)
	}
	return nil
}
