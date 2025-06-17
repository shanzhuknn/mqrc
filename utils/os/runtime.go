package os

import (
	"fmt"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

var includeRegexp = regexp.MustCompile(`\\*`)
var excludeRegexp = regexp.MustCompile(`logger*|logrus*|sql*|rifflock*|kataras*|util/*`)

// RuntimeLocation 获取正在运行的文件名称、文件所在行、函数名
func RuntimeLocation() (filename string, line int, funcName string) {
	var pc uintptr
	var ok bool
	var i int

	for {
		pc, filename, line, ok = runtime.Caller(i)

		if ok && (includeRegexp.MatchString(filename) && !excludeRegexp.MatchString(filename)) {
			funcName = runtime.FuncForPC(pc).Name()
			fns := strings.Split(funcName, "/")
			if len(fns) > 1 {
				dir := strings.Join(fns[1:len(fns)-1], "/")
				directPkg := strings.Split(fns[len(fns)-1], ".")[0]
				filename = fmt.Sprintf("%s/%s/%s", dir, directPkg, filepath.Base(filename))
			} else {
				//println(filename)
				dir := strings.Split(filepath.Dir(filename), "\\")
				//for i := range dir {
				//	println(dir[i])
				//}
				filename = fmt.Sprintf("%s/%s", strings.Join(dir[len(dir)-1:], "/"), filepath.Base(filename))
			}

			funcName = filepath.Base(funcName)
			break
		}

		i++
	}

	return filename, line, funcName
}
