package log

import (
	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

type logger struct {
	*logrus.Logger
}

type LogE struct {
	Out             string
	Level           string
	Fmt             string
	JsonPrettyPrint bool
	OutColor        bool
	ReportCaller    bool
	TimestampFormat string
	FileConf        *lumberjack.Logger ` toml:"fileconf"`
}

var (
	defaultLog *logger
	logE       *LogE
)

func InitLogger(parmLog *LogE) *logger {
	if defaultLog == nil {
		initLog(parmLog)
	}
	return defaultLog
}

func initLog(parmLog *LogE) {
	logE = parmLog
	defaultLog = &logger{}
	defaultLog.Logger = newLogrusLogger()
}

func Debug(args ...interface{}) {
	defaultLog.Debugln(args...)
}

func Trace(args ...interface{}) {
	defaultLog.Traceln(args...)
}

func Info(args ...interface{}) {
	defaultLog.Infoln(args...)
}

func Warn(args ...interface{}) {
	defaultLog.Warnln(args...)
}

func Error(args ...interface{}) {
	defaultLog.Errorln(args...)
}

func Panic(args ...interface{}) {
	defaultLog.Panicln(args...)
}

func Fatal(args ...interface{}) {
	defaultLog.Fatalln(args...)
}

func Tracef(format string, args ...interface{}) {
	defaultLog.Tracef(format, args...)
}

func Debugf(format string, args ...interface{}) {
	defaultLog.Debugf(format, args...)
}

func Infof(format string, args ...interface{}) {
	defaultLog.Infof(format, args...)
}

func Warnf(format string, args ...interface{}) {
	defaultLog.Warnf(format, args...)
}

func Errorf(format string, args ...interface{}) {
	defaultLog.Errorf(format, args...)
}

func Panicf(format string, args ...interface{}) {
	defaultLog.Panicf(format, args...)
}

func Fatalf(format string, args ...interface{}) {
	defaultLog.Fatalf(format, args...)
}
