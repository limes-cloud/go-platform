# 分布式锁 (library/lock)

> 包路径：`github.com/limes-cloud/kratosx/library/lock`
>
> 本文以 kratosx `v1.3.5` 的实际 API 为准。`lock.Lock()`、`lock.TryLock()` 是旧接口，禁止在新代码中使用。

## 唯一入口

业务代码统一通过 `core.Context.Lock()` 获取锁，不直接调用 `lock.New()`：

```go
func (c Context) Lock(key string, opts ...lock.LockOption) lock.Lock {
    return lock.New(c.Ctx(), key, opts...)
}
```

```go
lk := ctx.Lock(
    accountLockKey(app, id),
    lock.WithLockTimeout(30*time.Second),
    lock.WithLockAutoRenewal(),
)
if err := lk.Acquire(); err != nil {
    ctx.Logger().Warnw("msg", "acquire account lock error", "id", id, "err", err.Error())
    return errors.UpdateError("账号正在处理中，请稍后重试")
}
defer func() {
    if err := lk.Release(); err != nil {
        ctx.Logger().Warnw("msg", "release account lock error", "id", id, "err", err.Error())
    }
}()
```

- `Acquire()` 阻塞等待，直到获取成功或 `ctx` 取消；不是获取一次失败就返回。
- `TryAcquire()` 非阻塞，返回 `(bool, error)`；`ok=false` 表示锁已被其他请求持有，不是系统错误。
- `Release()` 使用 Lua 校验持有者后原子删除，必须 `defer` 调用；释放失败只记录日志，不覆盖业务结果。
- `WithLockAutoRenewal()` 在持有锁期间自动续期；临界区可能超过一个租期时必须开启。
- `WithLockTimeout()` 是锁租期，不是最长等待时间；`WithLockAcquireWaitTime()` 配置的是重试间隔。
- 多 Redis 实例时通过 `lock.WithRedis("cache")` 明确选择实例；单实例使用默认实例。

## 锁 Key

- 业务 key 必须带租户和领域前缀，例如 `amei:{app}:account:lock:{id}`。
- key 由集中函数生成，禁止在 service 各处拼字符串。
- `lock.New()` 会在 Redis key 前自动追加 `lock:`；业务侧仍按 `amei:` 开头描述和排查。
- 不使用可能来自用户的原始字符串作为 key 片段；`app` 只能来自 `ctx.AppKey()`。

当前账号域的锁约定：

| 场景 | Key | 租期 | 获取方式 |
|---|---|---|---|
| 账号状态、`ext`、容量、每日计数 | `amei:{app}:account:lock:{id}` | 30 秒 | `Acquire()` + 自动续期 |
| 扫码状态轮询 | `amei:{app}:account:qr:lock:{sessionID}` | 20 秒 | `TryAcquire()` + 自动续期 |

## 使用约束

1. 锁在 service 层获取和释放，repository 只执行数据操作，不隐式加业务锁。
2. 获取锁后必须重新读取实体或会话，再基于最新状态计算并写回；禁止使用获取锁前的快照。
3. 同一实体的状态、扩展字段、容量和额度计数等写路径必须共享同一把实体级锁。
4. `TryAcquire()` 失败时直接返回已持久化状态，不调用外部平台、不做写回。
5. 锁和事务同时使用时，锁包住整个事务，事务提交后才能释放锁。
6. 临界区只包含保护共享状态所需的操作；会自动续期也不得无限扩大锁范围。
7. 获取失败统一转换为业务错误，不向客户端暴露 Redis、key 或锁实现细节。

## 适用场景

- 账号状态、`ext` 配置、容量与每日额度的读改写。
- 扫码会话轮询等需要防止并发重复请求外部平台的流程。
- 定时任务、后台任务防重复执行。
- 其他跨实例的资源竞争保护。

一次性凭证的“读取即失效”使用 Redis `GETDEL`，并与业务锁配合；锁本身不能替代凭证的原子消费。
