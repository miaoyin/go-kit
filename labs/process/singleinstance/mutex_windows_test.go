package singleinstance

import (
    "fmt"
    "testing"
    "time"
)

//TestWindows_mutex 创建锁
// 真实Name: \Sessions\1\BaseNamedObjects\MyApp-xxxx-GUID
func TestWindows_mutex(t *testing.T) {
    lk := newMutexLock("Local\\MyApp-xxxx-GUID")
    err := lk.TryLock()
    fmt.Println(err)
    time.Sleep(5*time.Minute)
}