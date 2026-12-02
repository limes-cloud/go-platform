package repository

import (
	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/types"
)

// Descriptor 渠道能力声明。
type Descriptor struct {
	PlatformCode   types.PlatformCode
	PlatformName   string
	ChannelCode    types.ChannelCode
	ChannelName    string
	AdapterVersion string
	APIMode        string
	ContentTypes   map[types.ContentType]ContentCapability
	AuthTypes      []string
	PublishModes   []string
}

// PlatformDescriptor 聚合一个平台及其已实现渠道。
type PlatformDescriptor struct {
	PlatformCode types.PlatformCode
	PlatformName string
	Logo         string
	AuthMethods  []PlatformAuthMethod
	Channels     []Descriptor
}

// PlatformAuthMethod 平台支持的账号授权方式。
type PlatformAuthMethod struct {
	Code   string
	Name   string
	Type   string
	Fields []PlatformAuthField
}

// PlatformAuthField 授权方式要求的输入字段。
type PlatformAuthField struct {
	Key         string
	Label       string
	InputType   string
	Required    bool
	Secret      bool
	Placeholder string
}

// ContentCapability 单一内容类型的能力与限制。
type ContentCapability struct {
	Supported      bool
	MaxTitleLength int
	MaxBodyLength  int
	MaxImages      int
	MaxImageBytes  int64
	ImageMIMEs     []string
}

// Supports 判断渠道是否支持指定内容类型。
func (d Descriptor) Supports(contentType types.ContentType) bool {
	capability, ok := d.ContentTypes[contentType]
	return ok && capability.Supported
}

// Clone 返回可安全交给调用方修改的能力声明副本。
func (d Descriptor) Clone() Descriptor {
	cloned := d
	cloned.AuthTypes = append([]string(nil), d.AuthTypes...)
	cloned.PublishModes = append([]string(nil), d.PublishModes...)
	cloned.ContentTypes = make(map[types.ContentType]ContentCapability, len(d.ContentTypes))
	for contentType, capability := range d.ContentTypes {
		capability.ImageMIMEs = append([]string(nil), capability.ImageMIMEs...)
		cloned.ContentTypes[contentType] = capability
	}
	return cloned
}

// Channel 所有分发渠道必须具备的描述能力。
type Channel interface {
	// Descriptor 返回渠道能力声明。
	Descriptor() Descriptor
}

// SessionChecker 支持账号会话检查的分发渠道。
type SessionChecker interface {
	// CheckAccount 检查账号渠道会话。
	CheckAccount(ctx core.Context, account types.Account) (*types.Session, error)
}

// Publisher 支持内容发布的分发渠道。
type Publisher interface {
	// Publish 向渠道发布内容。
	Publish(ctx core.Context, request types.PublishRequest) (*types.PublishResult, error)
}

// ChannelResolver 按平台解析已注册分发渠道。
type ChannelResolver interface {
	// Resolve 按渠道标识解析渠道。
	Resolve(ctx core.Context, code types.ChannelCode) (Channel, bool)
	// List 返回全部已注册渠道。
	List(ctx core.Context) []Channel
}

// PlatformCatalog 返回代码中定义的平台及授权方式。
type PlatformCatalog interface {
	// ListPlatforms 返回全部平台。
	ListPlatforms(ctx core.Context) []PlatformDescriptor
	// ResolvePlatform 按平台标识解析平台。
	ResolvePlatform(ctx core.Context, code types.PlatformCode) (PlatformDescriptor, bool)
}
