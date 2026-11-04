package zap

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Branch struct {
	Name  string
	Match func(ent zapcore.Entry, fields []zap.Field) bool
	Core  zapcore.Core
}

// teeCore 多core
// core支持不同编码, NewMultiWriteSyncer不支持自定义编码
// 为什么用Tee,而不是订阅, 订阅更加灵活?
type teeCore struct {
	branches []Branch
}

func NewTeeCore(branches ...Branch) zapcore.Core {
	return &teeCore{branches: branches}
}

func (t *teeCore) Enabled(lvl zapcore.Level) bool {
	for _, b := range t.branches {
		if b.Core.Enabled(lvl) {
			return true
		}
	}
	return false
}

func (t *teeCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if !t.Enabled(ent.Level) {
		return ce
	}
	for _, b := range t.branches {
		if b.Match != nil && !b.Match(ent, nil) {
			continue
		}
		if b.Core.Enabled(ent.Level) {
			ce = ce.AddCore(ent, b.Core)
		}
	}
	return ce
}

func (t *teeCore) Write(ent zapcore.Entry, fields []zap.Field) error {
	var firstErr error
	for _, b := range t.branches {
		if b.Match != nil && !b.Match(ent, fields) {
			continue
		}
		if err := b.Core.Write(ent, fields); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (t *teeCore) Sync() error {
	var firstErr error
	for _, b := range t.branches {
		if err := b.Core.Sync(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (t *teeCore) With(fields []zapcore.Field) zapcore.Core {
	newBranches := make([]Branch, 0, len(t.branches))
	for _, b := range t.branches {
		newB := b
		newB.Core = b.Core.With(fields)
		newBranches = append(newBranches, newB)
	}
	return NewTeeCore(newBranches...)
}
