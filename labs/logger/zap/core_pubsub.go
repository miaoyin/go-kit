package zap

import (
	"sync"
	"sync/atomic"

	"go.uber.org/zap/zapcore"
)

type SubscriberFunc func(ent zapcore.Entry, fields []zapcore.Field)

type subItem struct {
	//禁止close, 会panic
	ch        chan event
	fn        SubscriberFunc
	core      zapcore.Core
	wg        sync.WaitGroup
	done      chan struct{}
	closeOnce sync.Once
}

type subSnapshot struct {
	items []*subItem
}

type PubSubCore struct {
	levelEnabler zapcore.LevelEnabler

	mu       sync.RWMutex
	nextID   uint64
	funcSubs map[uint64]*subItem
	coreSubs map[zapcore.Core]*subItem
	//快照
	snapshot atomic.Pointer[subSnapshot]
}

type event struct {
	ent    zapcore.Entry
	fields []zapcore.Field
}

func NewPubSubCore(lvl zapcore.LevelEnabler) *PubSubCore {
	c := &PubSubCore{
		levelEnabler: lvl,
		funcSubs:     make(map[uint64]*subItem),
		coreSubs:     make(map[zapcore.Core]*subItem),
	}
	c.refreshSnapshot()
	return c
}

func (c *PubSubCore) refreshSnapshot() {
	snap := &subSnapshot{
		items: make([]*subItem, 0),
	}
	for _, item := range c.funcSubs {
		snap.items = append(snap.items, item)
	}
	for _, item := range c.coreSubs {
		snap.items = append(snap.items, item)
	}
	c.snapshot.Store(snap)
}

func (c *PubSubCore) SubscribeFunc(f SubscriberFunc, chanSize int) uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	ch := make(chan event, chanSize)
	item := &subItem{ch: ch, fn: f, done: make(chan struct{})}

	//异步消费
	item.wg.Add(1)
	go func() {
		defer item.wg.Done()
		select {
		case <-item.done:
			return
		case ev := <-ch:
			f(ev.ent, ev.fields)
		}
	}()
	//注册
	id := atomic.AddUint64(&c.nextID, 1)
	c.funcSubs[id] = item
	c.refreshSnapshot()
	return id
}

// UnsubscribeFunc 取消回调订阅
func (c *PubSubCore) UnsubscribeFunc(id uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	it, ok := c.funcSubs[id]
	if !ok {
		return
	}
	delete(c.funcSubs, id)
	it.closeOnce.Do(func() {
		close(it.done)
	})
	it.wg.Wait()
	c.refreshSnapshot()
}

func (c *PubSubCore) SubscribeCore(sub zapcore.Core, chanSize int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ch := make(chan event, chanSize)
	item := &subItem{ch: ch, core: sub, done: make(chan struct{})}

	//异步消费
	item.wg.Add(1)
	go func() {
		defer item.wg.Done()
		for {
			select {
			case <-item.done:
				//排空
				for {
					select {
					case ev := <-item.ch:
						if item.fn != nil {
							item.fn(ev.ent, ev.fields)
						} else if item.core != nil {
							_ = item.core.Write(ev.ent, ev.fields)
						}
					default:
						return
					}
				}
			case ev := <-ch:
				_ = sub.Write(ev.ent, ev.fields)
			}
		}
	}()
	//注册
	c.coreSubs[sub] = item
	c.refreshSnapshot()
}

// UnsubscribeCore 取消core订阅
func (c *PubSubCore) UnsubscribeCore(sub zapcore.Core) {
	c.mu.Lock()
	defer c.mu.Unlock()
	it, ok := c.coreSubs[sub]
	if !ok {
		return
	}
	delete(c.coreSubs, sub)
	it.closeOnce.Do(func() {
		close(it.done)
	})
	it.wg.Wait()
	c.refreshSnapshot()
}

func (c *PubSubCore) Enabled(lvl zapcore.Level) bool {
	return c.levelEnabler.Enabled(lvl)
}

func (c *PubSubCore) With(fields []zapcore.Field) zapcore.Core {
	// 复制一个新PubSubCore，并且把所有core订阅者都With一遍
	c.mu.RLock()
	defer c.mu.RUnlock()
	newCore := &PubSubCore{
		levelEnabler: c.levelEnabler,
		funcSubs:     make(map[uint64]*subItem),
		coreSubs:     make(map[zapcore.Core]*subItem),
	}
	for id, it := range c.funcSubs {
		newCore.funcSubs[id] = it
	}
	for subCore, it := range c.coreSubs {
		newCore.coreSubs[subCore.With(fields)] = it
	}
	newCore.refreshSnapshot()
	return newCore
}

func (c *PubSubCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(ent.Level) {
		return ce.AddCore(ent, c)
	}
	return ce
}

func (c *PubSubCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	snap := c.snapshot.Load()
	for _, it := range snap.items {
		ev := event{ent: ent, fields: fields}
		select {
		case <-it.done:
			continue
		case it.ch <- ev:
		default:
			// 该订阅者队列满，单独丢弃，不影响别人
		}
	}
	return nil
}

func (c *PubSubCore) Sync() error {
	var err error
	snap := c.snapshot.Load()
	for _, it := range snap.items {
		if it.core == nil {
			continue
		}
		if e := it.core.Sync(); e != nil && err == nil {
			err = e
		}
	}
	return err
}

func (c *PubSubCore) Close() error {
	snap := c.snapshot.Load()
	var wgs []*sync.WaitGroup
	for _, it := range snap.items {
		it.closeOnce.Do(func() {
			close(it.done)
		})
		wgs = append(wgs, &it.wg)
	}
	for _, wg := range wgs {
		wg.Wait()
	}
	return nil
}
