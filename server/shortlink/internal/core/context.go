package core

import (
	"context"

	"github.com/limes-cloud/kratosx"
)

// Context 业务上下文。
type Context struct {
	kratosx.Context
}

// Transaction 在事务中执行回调。
func (c Context) Transaction(fn func(ctx Context) error, name ...string) error {
	return c.Context.Transaction(func(ctx kratosx.Context) error {
		return fn(Context{Context: ctx})
	}, name...)
}

// Config 获取业务配置。
func (Context) Config() *Conf {
	return conf
}

// Clone 克隆上下文并移除取消信号。
func (c Context) Clone() Context {
	return MustContext(context.WithoutCancel(c.Context))
}

// MustContext 将标准 context 转为业务上下文。
func MustContext(ctx context.Context, opts ...kratosx.ContextOptionFunc) Context {
	return Context{
		Context: kratosx.MustContext(ctx, opts...),
	}
}
