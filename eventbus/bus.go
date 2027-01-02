package eventbus

import (
    "path"
    "reflect"
    "runtime"
    "sync"
    "time"
)

// matchTopic 匹配 topic 与 pattern, 精确相等或 path.Match 通配
func matchTopic(pattern, topic string) bool {
    if pattern == topic {
        return true
    }
    ok, err := path.Match(pattern, topic)
    return err == nil && ok
}

// hookList 线程安全的事件函数集合, 供各总线实现复用
type hookList struct {
    mu    sync.RWMutex
    hooks []EventHooks
}

func (l *hookList) add(hooks EventHooks) {
    l.mu.Lock()
    l.hooks = append(l.hooks, hooks)
    l.mu.Unlock()
}

func (l *hookList) snapshot() []EventHooks {
    l.mu.RLock()
    out := make([]EventHooks, len(l.hooks))
    copy(out, l.hooks)
    l.mu.RUnlock()
    return out
}

func (l *hookList) emitSubscribe(info SubscriberInfo) {
    for _, h := range l.snapshot() {
        if h.OnSubscribe != nil {
            h.OnSubscribe(info)
        }
    }
}

func (l *hookList) emitUnsubscribe(id uint64) {
    for _, h := range l.snapshot() {
        if h.OnUnsubscribe != nil {
            h.OnUnsubscribe(id)
        }
    }
}

func (l *hookList) emitClear() {
    for _, h := range l.snapshot() {
        if h.OnClear != nil {
            h.OnClear()
        }
    }
}


// defaultBufSize 订阅 channel 默认缓冲大小
const defaultBufSize = 0

// SubscribeOption 订阅可选项
type SubscribeOption func(*subscribeConfig)

type subscribeConfig struct {
    bufSize int
    name    string
    meta    map[string]any
}

// WithBufferSize 指定该订阅的 channel 缓冲大小
func WithBufferSize(size int) SubscribeOption {
    return func(c *subscribeConfig) {
        if size < 0 {
            size = 0
        }
        c.bufSize = size
    }
}

// WithName 指定该订阅的名称, 用于注册表记录与排查
func WithName(name string) SubscribeOption {
    return func(c *subscribeConfig) {
        c.name = name
    }
}

// WithMeta 为订阅附加自定义元信息, 记录在 SubscriberInfo.Meta 中
func WithMeta(key string, value any) SubscribeOption {
    return func(c *subscribeConfig) {
        if c.meta == nil {
            c.meta = make(map[string]any)
        }
        c.meta[key] = value
    }
}

func resolveSubConfig(opts ...SubscribeOption) subscribeConfig {
    c := subscribeConfig{bufSize: defaultBufSize}
    for _, opt := range opts {
        if opt != nil {
            opt(&c)
        }
    }
    return c
}

// funcName 返回回调函数名, 未设置 WithName 时作为订阅者默认名称
func funcName(fn func(topic string, evt any)) string {
    if fn == nil {
        return ""
    }
    if f := runtime.FuncForPC(reflect.ValueOf(fn).Pointer()); f != nil {
        return f.Name()
    }
    return ""
}

func newSubscriberInfo(id uint64, cfg subscribeConfig, fn func(topic string, evt any), pattern string) SubscriberInfo {
    name := cfg.name
    if name == "" {
        name = funcName(fn)
    }
    return SubscriberInfo{
        ID:         id,
        Pattern:    pattern,
        Name:       name,
        BufferSize: cfg.bufSize,
        CreatedAt:  time.Now(),
        Meta:       cloneMeta(cfg.meta),
    }
}

// EventBus 支持 topic 的事件总线接口
// 一个总线实例可承载多个 topic, pattern 支持通配/模糊匹配
// 载荷以 any 传递, 由订阅方按实际类型自行判断
type EventBus interface {
    // Subscribe 订阅 topic 或通配 pattern, 返回订阅ID, 用于取消订阅
    // fn 的第一个参数为实际发布时命中的 topic, 便于通配订阅区分来源
    Subscribe(pattern string, fn func(topic string, evt any), opts ...SubscribeOption) uint64
    // Unsubscribe 取消订阅
    Unsubscribe(id uint64)
    // Publish 向指定 topic 发布事件
    Publish(topic string, evt any)
}

// SubscribeAs 订阅并按类型 T 过滤载荷, 忽略 topic
func SubscribeAs[T any](bus EventBus, pattern string, fn func(T), opts ...SubscribeOption) uint64 {
    if fn == nil {
        return 0
    }
    return bus.Subscribe(pattern, func(_ string, evt any) {
        if v, ok := evt.(T); ok {
            fn(v)
        }
    }, opts...)
}

// SubscribeTopicAs 订阅并按类型 T 过滤载荷, 同时把命中的 topic 传给回调
func SubscribeTopicAs[T any](bus EventBus, pattern string, fn func(topic string, evt T), opts ...SubscribeOption) uint64 {
    if fn == nil {
        return 0
    }
    return bus.Subscribe(pattern, func(topic string, evt any) {
        if v, ok := evt.(T); ok {
            fn(topic, v)
        }
    }, opts...)
}