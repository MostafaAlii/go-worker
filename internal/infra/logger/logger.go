package logger

import (
    "log"
    "sync"
)

var (
    inst *log.Logger
    once sync.Once
)

func GetLogger() *log.Logger {
    once.Do(func() {
        inst = log.Default()
    })
    return inst
}