package eventbus

import "testing"

func TestRegistry(t *testing.T) {
    buses := []struct {
        name string
        new  func() EventBus
    }{
        {"CallbackBus", func() EventBus { return NewCallbackBus() }},
        {"ChanBus", func() EventBus { return NewChanBus(nil) }},
        {"RxBus", func() EventBus {
            b := NewRxBus()
            t.Cleanup(b.Close)
            return b
        }},
    }

    for _, tc := range buses {
        t.Run(tc.name, func(t *testing.T) {
            bus := tc.new()
            reg := RegistryOf(bus)
            fn := func(string, any) {}

            id1 := bus.Subscribe("order.*", fn, WithName("order-sub"), WithBufferSize(4), WithMeta("module", "order"))
            id2 := bus.Subscribe("payment.created", fn)
            if reg.Count() != 2 {
                t.Fatalf("Count = %d, want 2", reg.Count())
            }

            info, ok := reg.Get(id1)
            if !ok {
                t.Fatal("Get(id1) not found")
            }
            if info.Pattern != "order.*" || info.Name != "order-sub" || info.CreatedAt.IsZero() {
                t.Fatalf("unexpected info: %+v", info)
            }
            if info.Meta["module"] != "order" {
                t.Fatalf("Meta = %+v, want module=order", info.Meta)
            }
            // 返回的 Meta 是副本, 修改不影响注册表内部数据
            info.Meta["module"] = "mutated"
            infoAgain, _ := reg.Get(id1)
            if infoAgain.Meta["module"] != "order" {
                t.Fatalf("Meta was mutated internally: %+v", infoAgain.Meta)
            }
            if _, ok := reg.Get(id2); !ok {
                t.Fatal("Get(id2) not found")
            }
            // 未指定 WithName 时回退为函数名
            info2, _ := reg.Get(id2)
            if info2.Name == "" {
                t.Fatal("default subscriber name is empty")
            }

            list := reg.List()
            if len(list) != 2 || list[0].ID != id1 || list[1].ID != id2 {
                t.Fatalf("List = %+v", list)
            }

            matched := reg.Match("order.created")
            if len(matched) != 1 || matched[0].ID != id1 {
                t.Fatalf("Match(order.created) = %+v", matched)
            }

            bus.Unsubscribe(id1)
            if reg.Count() != 1 {
                t.Fatalf("after Unsubscribe Count = %d, want 1", reg.Count())
            }
            if _, ok := reg.Get(id1); ok {
                t.Fatal("id1 still in registry after Unsubscribe")
            }

            bus.Unsubscribe(id2)
            if reg.Count() != 0 {
                t.Fatalf("after Unsubscribe all Count = %d, want 0", reg.Count())
            }
        })
    }
}

type customRegistry struct {
    *Registry
    cleared int
}

func (c *customRegistry) Clear() {
    c.cleared++
    c.Registry.Clear()
}

func TestAttachCustomRegistry(t *testing.T) {
    bus := NewChanBus(nil)
    custom := &customRegistry{Registry: NewRegistry()}
    AttachRegistry(bus, custom)
    // 可同时挂载多个注册表
    builtin := RegistryOf(bus)

    id := bus.Subscribe("order.*", func(string, any) {})
    if custom.Count() != 1 || builtin.Count() != 1 {
        t.Fatalf("Count custom=%d builtin=%d, want 1", custom.Count(), builtin.Count())
    }

    bus.Unsubscribe(id)
    if custom.Count() != 0 || builtin.Count() != 0 {
        t.Fatalf("after Unsubscribe Count custom=%d builtin=%d, want 0", custom.Count(), builtin.Count())
    }
}
