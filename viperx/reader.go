package viperx

import (
	"errors"

	"github.com/spf13/viper"
)

type Reader interface {
	IsSet(key string) bool
	GetString(key string) string
	GetInt(key string) int
	GetBool(key string) bool
	GetAny(key string) interface{}
	AllSettings() map[string]any
	Unmarshal(key string, v any) error
}

type reader struct {
	inner *viper.Viper
}

func WrapReader(vp *viper.Viper) Reader {
	return &reader{inner: vp}
}

//-----------------------------------
//   读
//-----------------------------------

func (s *reader) GetString(key string) string {
	return s.inner.GetString(key)
}

func (s *reader) GetBool(key string) bool {
	return s.inner.GetBool(key)
}

func (s *reader) GetInt(key string) int {
	return s.inner.GetInt(key)
}

func (s *reader) Unmarshal(key string, rawVal any) error {
	if key == "" {
		return s.inner.Unmarshal(rawVal)
	}
	sub := s.inner.Sub(key)
	if sub == nil {
		return errors.New("no sub key")
	}
	return sub.Unmarshal(rawVal)
}

func (s *reader) AllSettings() map[string]any {
	return s.inner.AllSettings()
}

func (s *reader) IsSet(key string) bool {
	return s.inner.IsSet(key)
}

func (s *reader) GetAny(key string) any {
	return s.inner.Get(key)
}
