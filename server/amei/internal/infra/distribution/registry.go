// Package distribution 提供分发渠道注册表。
package distribution

import (
	"errors"
	"fmt"
	"sort"
	"sync"

	"github.com/limes-cloud/amei/internal/core"
	"github.com/limes-cloud/amei/internal/domain/repository"
	"github.com/limes-cloud/amei/internal/types"
)

var _ repository.ChannelResolver = (*Registry)(nil)

// Registry 保存已注册的分发渠道。
type Registry struct {
	mu       sync.RWMutex
	channels map[types.ChannelCode]repository.Channel
}

// NewRegistry 创建并初始化渠道注册表。
func NewRegistry(channels ...repository.Channel) (*Registry, error) {
	registry := &Registry{
		channels: make(map[types.ChannelCode]repository.Channel, len(channels)),
	}
	for _, channel := range channels {
		if err := registry.Register(channel); err != nil {
			return nil, err
		}
	}
	return registry, nil
}

// Register 注册一个分发渠道。
func (r *Registry) Register(channel repository.Channel) error {
	if channel == nil {
		return errors.New("channel is nil")
	}
	descriptor := channel.Descriptor()
	code := descriptor.ChannelCode
	if code == "" {
		return errors.New("channel platform code is empty")
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.channels == nil {
		r.channels = make(map[types.ChannelCode]repository.Channel)
	}
	if _, exists := r.channels[code]; exists {
		return fmt.Errorf("channel %q already registered", code)
	}
	r.channels[code] = channel
	return nil
}

// Resolve 按平台标识查找分发渠道。
func (r *Registry) Resolve(
	_ core.Context,
	code types.ChannelCode,
) (repository.Channel, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	channel, ok := r.channels[code]
	return channel, ok
}

// List 返回全部已注册渠道。
func (r *Registry) List(_ core.Context) []repository.Channel {
	r.mu.RLock()
	defer r.mu.RUnlock()
	codes := make([]types.ChannelCode, 0, len(r.channels))
	for code := range r.channels {
		codes = append(codes, code)
	}
	sort.Slice(codes, func(i, j int) bool {
		return codes[i] < codes[j]
	})
	list := make([]repository.Channel, 0, len(codes))
	for _, code := range codes {
		list = append(list, r.channels[code])
	}
	return list
}
