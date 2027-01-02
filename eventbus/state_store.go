package eventbus

import "sync"

// StateStore 按订阅ID管理业务自定义的运行期状态, 状态类型 T 由使用方定义
// 通过总线事件函数自动在订阅/取消订阅/清空时创建、删除、清空状态
type StateStore[T any] struct {
    mu      sync.RWMutex
    states  map[uint64]T
    factory func(SubscriberInfo) T
}

// NewStateStore 创建状态存储并挂载到总线的事件函数上, factory 为空时使用 T 的零值
// 需在订阅之前创建, 才能跟踪到该总线之后的订阅
func NewStateStore[T any](bus EventBus, factory func(SubscriberInfo) T) *StateStore[T] {
    s := &StateStore[T]{
        states:  make(map[uint64]T),
        factory: factory,
    }
    if h, ok := bus.(Hookable); ok {
        h.AddHooks(EventHooks{
            OnSubscribe:   s.create,
            OnUnsubscribe: s.Delete,
            OnClear:       s.Clear,
        })
    }
    return s
}

func (s *StateStore[T]) create(info SubscriberInfo) {
    if info.ID == 0 {
        return
    }
    var state T
    if s.factory != nil {
        state = s.factory(info)
    }
    s.mu.Lock()
    s.states[info.ID] = state
    s.mu.Unlock()
}

// Get 按订阅ID查询状态
func (s *StateStore[T]) Get(id uint64) (T, bool) {
    s.mu.RLock()
    state, ok := s.states[id]
    s.mu.RUnlock()
    return state, ok
}

// Update 按订阅ID更新状态; 仅当该订阅存在时执行 fn 并写回, 返回更新后的状态
func (s *StateStore[T]) Update(id uint64, fn func(T) T) (T, bool) {
    var zero T
    if fn == nil {
        return s.Get(id)
    }
    s.mu.Lock()
    state, ok := s.states[id]
    if !ok {
        s.mu.Unlock()
        return zero, false
    }
    state = fn(state)
    s.states[id] = state
    s.mu.Unlock()
    return state, true
}

// Delete 移除订阅对应的状态
func (s *StateStore[T]) Delete(id uint64) {
    if id == 0 {
        return
    }
    s.mu.Lock()
    delete(s.states, id)
    s.mu.Unlock()
}

// Count 返回当前状态条目数量
func (s *StateStore[T]) Count() int {
    s.mu.RLock()
    n := len(s.states)
    s.mu.RUnlock()
    return n
}

// Snapshot 返回当前所有状态的浅拷贝
func (s *StateStore[T]) Snapshot() map[uint64]T {
    s.mu.RLock()
    out := make(map[uint64]T, len(s.states))
    for id, state := range s.states {
        out[id] = state
    }
    s.mu.RUnlock()
    return out
}

// Clear 清空所有状态
func (s *StateStore[T]) Clear() {
    s.mu.Lock()
    s.states = make(map[uint64]T)
    s.mu.Unlock()
}
