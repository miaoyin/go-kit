package eventbus

import (
    "sort"
    "sync"
    "time"
)

// SubscriberInfo 订阅者元信息
type SubscriberInfo struct {
    ID         uint64
    Pattern    string
    Name       string
    BufferSize int
    CreatedAt  time.Time
    // Meta 订阅时通过 WithMeta 附加的自定义元信息
    Meta map[string]any
}

// cloneMeta 复制元信息, 避免注册表内部数据被外部修改
func cloneMeta(meta map[string]any) map[string]any {
    if len(meta) == 0 {
        return nil
    }
    out := make(map[string]any, len(meta))
    for k, v := range meta {
        out[k] = v
    }
    return out
}

// Registry 记录总线上所有订阅者信息, 线程安全
type Registry struct {
    mu   sync.RWMutex
    subs map[uint64]SubscriberInfo
}

func NewRegistry() *Registry {
    return &Registry{
        subs: make(map[uint64]SubscriberInfo),
    }
}

// Register 记录一个订阅者
func (r *Registry) Register(info SubscriberInfo) {
    if info.ID == 0 {
        return
    }
    if info.CreatedAt.IsZero() {
        info.CreatedAt = time.Now()
    }
    info.Meta = cloneMeta(info.Meta)
    r.mu.Lock()
    r.subs[info.ID] = info
    r.mu.Unlock()
}

// Unregister 移除订阅者
func (r *Registry) Unregister(id uint64) {
    if id == 0 {
        return
    }
    r.mu.Lock()
    delete(r.subs, id)
    r.mu.Unlock()
}

// Get 按订阅ID查询
func (r *Registry) Get(id uint64) (SubscriberInfo, bool) {
    r.mu.RLock()
    info, ok := r.subs[id]
    r.mu.RUnlock()
    if ok {
        info.Meta = cloneMeta(info.Meta)
    }
    return info, ok
}

// Count 返回当前订阅者数量
func (r *Registry) Count() int {
    r.mu.RLock()
    n := len(r.subs)
    r.mu.RUnlock()
    return n
}

// List 返回所有订阅者, 按ID升序
func (r *Registry) List() []SubscriberInfo {
    r.mu.RLock()
    out := make([]SubscriberInfo, 0, len(r.subs))
    for _, info := range r.subs {
        info.Meta = cloneMeta(info.Meta)
        out = append(out, info)
    }
    r.mu.RUnlock()
    sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
    return out
}

// Match 返回 pattern 能匹配该 topic 的订阅者, 按ID升序
func (r *Registry) Match(topic string) []SubscriberInfo {
    r.mu.RLock()
    out := make([]SubscriberInfo, 0, len(r.subs))
    for _, info := range r.subs {
        if matchTopic(info.Pattern, topic) {
            info.Meta = cloneMeta(info.Meta)
            out = append(out, info)
        }
    }
    r.mu.RUnlock()
    sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
    return out
}

// Clear 清空注册表
func (r *Registry) Clear() {
    r.mu.Lock()
    r.subs = make(map[uint64]SubscriberInfo)
    r.mu.Unlock()
}

// SubscriberRegistry 订阅者注册表接口, 默认实现为 Registry, 可自定义替换
type SubscriberRegistry interface {
    Register(info SubscriberInfo)
    Unregister(id uint64)
    Get(id uint64) (SubscriberInfo, bool)
    Count() int
    List() []SubscriberInfo
    Match(topic string) []SubscriberInfo
    Clear()
}

var _ SubscriberRegistry = (*Registry)(nil)

// EventHooks 订阅生命周期事件函数, 由总线在订阅变化时回调
type EventHooks struct {
    OnSubscribe   func(SubscriberInfo)
    OnUnsubscribe func(uint64)
    OnClear       func()
}

// Hookable 可选接口, 总线支持挂载订阅生命周期事件函数
type Hookable interface {
    AddHooks(hooks EventHooks)
}

// AttachRegistry 将任意 SubscriberRegistry 实现挂载到总线的事件函数上, 返回该注册表
func AttachRegistry(bus EventBus, reg SubscriberRegistry) SubscriberRegistry {
    if reg == nil {
        return nil
    }
    if h, ok := bus.(Hookable); ok {
        h.AddHooks(EventHooks{
            OnSubscribe:   reg.Register,
            OnUnsubscribe: reg.Unregister,
            OnClear:       reg.Clear,
        })
    }
    return reg
}

// RegistryOf 创建默认 Registry 并挂载到总线的事件函数上, 返回随订阅变化自动同步的 Registry
func RegistryOf(bus EventBus) *Registry {
    reg := NewRegistry()
    AttachRegistry(bus, reg)
    return reg
}
