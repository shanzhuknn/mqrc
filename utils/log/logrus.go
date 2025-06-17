package log

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/sirupsen/logrus"
	osu "mqrc/utils/os"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
)

type out string
type formatter string
type color int
type level string

const (
	stdout out = "std"
	file   out = "file"
)

const (
	noColor color = 0
	red     color = 31
	green   color = 32
	yellow  color = 33
	blue    color = 36
	gray    color = 37
)

const (
	text  formatter = "text"
	jsonf formatter = "json"
)

const (
	unknown level = "UNKNOWN"
	trc     level = "TRC"
	dbg     level = "DBG"
	inf     level = "INF"
	wrn     level = "WRN"
	err     level = "ERR"
	fat     level = "FAT"
	pan     level = "PAN"
)

type textLogFormatter struct {
}

func (o out) string() string {
	return string(o)
}

func (f formatter) string() string {
	return string(f)
}

func (l level) string() string {
	return string(l)
}

func newLogrusLogger() *logrus.Logger {
	logger := logrus.New()
	lvl, err := logrus.ParseLevel(logE.Level)
	if err != nil {
		panic(err)
	}

	logger.Level = lvl
	logger.ReportCaller = logE.ReportCaller

	if logE.Fmt == text.string() {
		logger.Formatter = &textLogFormatter{}
	} else {
		logger.Formatter = &logrus.JSONFormatter{
			TimestampFormat: logE.TimestampFormat,
			PrettyPrint:     logE.JsonPrettyPrint,
			CallerPrettyfier: func(f *runtime.Frame) (string, string) {
				filename, line, funcName := osu.RuntimeLocation()

				if len(filename) == 0 {
					_, filename = path.Split(f.File)
				} else {
					filename = fmt.Sprintf("%s:%d", filename, line)
				}

				if len(funcName) == 0 {
					s := strings.Split(f.Function, ".")
					funcName = s[len(s)-1]
				}

				return funcName, filename
			},
		}
	}

	if logE.Out == file.string() {
		logger.SetOutput(logE.FileConf)
	} else {
		logger.SetOutput(os.Stdout)
	}

	return logger
}

func (f *textLogFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	var b *bytes.Buffer

	if entry.Buffer != nil {
		b = entry.Buffer
	} else {
		b = &bytes.Buffer{}
	}

	lv, lc := parseLevel(entry)
	fn, line, funcName := getEntryRuntimeLocation(entry)
	caller := ""

	if entry.HasCaller() && logE.ReportCaller {
		caller = fmt.Sprintf("%s:%d %s", fn, line, funcName)
	}

	if logE.Out == stdout.string() && logE.OutColor { //只有控制台输出才需要输出颜色，文件输出不需要颜色。
		_, err := fmt.Fprintf(b, "%s \x1b[%dm[%s] \x1b[0m%s - %s ",
			entry.Time.Format(logE.TimestampFormat), lc, lv, caller, entry.Message)
		if err != nil {
			panic(err)
		}
	} else {
		_, err := fmt.Fprintf(b, "%s [%s] %s - %-20s ",
			entry.Time.Format(logE.TimestampFormat), lv, caller, entry.Message)
		if err != nil {
			panic(err)
		}
	}

	if len(entry.Data) > 0 {
		outJsonEntry(b, entry)
	}

	b.WriteByte('\n')
	return b.Bytes(), nil
}

func parseLevel(entry *logrus.Entry) (level, color) {
	lv := unknown
	var lc color

	switch entry.Level {
	case logrus.TraceLevel:
		lv = trc
		lc = gray
	case logrus.DebugLevel:
		lv = dbg
		lc = gray
	case logrus.InfoLevel:
		lv = inf
		lc = blue
	case logrus.WarnLevel:
		lv = wrn
		lc = yellow
	case logrus.ErrorLevel:
		lv = err
		lc = red
	case logrus.FatalLevel:
		lv = fat
		lc = red
	case logrus.PanicLevel:
		lv = pan
		lc = red
	}

	return lv, lc
}

func outJsonEntry(b *bytes.Buffer, entry *logrus.Entry) {
	jb, err := json.Marshal(entry.Data)
	if err != nil {
		panic(err)
	}

	if _, err = fmt.Fprint(b, string(jb)); err != nil {
		panic(err)
	}
}

func getEntryRuntimeLocation(entry *logrus.Entry) (filename string, line int, funcName string) {
	filename, line, funcName = osu.RuntimeLocation()

	if len(filename) == 0 && line == 0 && len(funcName) == 0 {
		filename = filepath.Base(entry.Caller.File)
		line = entry.Caller.Line
		funcName = filepath.Base(entry.Caller.Function)
	}

	return filename, line, funcName
}
