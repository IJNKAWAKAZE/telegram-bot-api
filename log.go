package tgbotapi

import (
	"errors"
	stdlog "log"
	"os"
)

// BotLogger 是记录数据所需方法的接口。
//
// 使用该接口可以避免依赖标准 logger；我们只需要声明实际使用的
// 几个方法，并允许用户传入实现这些方法的任意 logger。
type BotLogger interface {
	Println(v ...interface{})
	Printf(format string, v ...interface{})
}

var log BotLogger = stdlog.New(os.Stderr, "", stdlog.LstdFlags)

// SetLogger 指定包应使用的记录器。
func SetLogger(logger BotLogger) error {
	if logger == nil {
		return errors.New("logger is nil")
	}
	log = logger
	return nil
}
