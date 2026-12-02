package core

import (
	"context"

	"github.com/limes-cloud/kratosx"
	"github.com/limes-cloud/kratosx/library/lock"
	"github.com/limes-cloud/manager/api/authorize"
)

// Context 业务上下文。
type Context struct {
	kratosx.Context
}

// Transaction 在事务上下文中执行函数。
func (c Context) Transaction(fn func(ctx Context) error, name ...string) error {
	return c.Context.Transaction(func(ctx kratosx.Context) error {
		return fn(Context{Context: ctx})
	}, name...)
}

// Config 返回业务配置。
func (Context) Config() *Conf {
	return conf
}

// Auth 返回管理端鉴权信息。
func (c Context) Auth() *authorize.CheckAuthReply {
	return authorize.Get(c.Context)
}

// Lock 创建指定 key 的分布式锁。
func (c Context) Lock(key string, opts ...lock.LockOption) lock.Lock {
	return lock.New(c.Ctx(), key, opts...)
}

// Clone 创建不受原请求取消影响的上下文。
func (c Context) Clone() Context {
	return MustContext(context.WithoutCancel(c.Context))
}

// MustContext 将标准上下文转换为业务上下文。
func MustContext(ctx context.Context, opts ...kratosx.ContextOptionFunc) Context {
	return Context{
		Context: kratosx.MustContext(ctx, opts...),
	}
}
