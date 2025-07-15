package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
)

const logPath = "D:\\JuPeng\\06gitlab-code\\mqrc\\try\\remote.log"

//
//func main() {
//	oscommand := exec.Command("/bin/bash", "-c", "cd /home/lirm/ && ls") //成功
//	stdout, err := oscommand.StdoutPipe()
//	if err != nil {
//		fmt.Println(err)
//		return
//	}
//	//转化命令
//	err = oscommand.Start()
//	if err != nil {
//		fmt.Println(err)
//		return
//	}
//
//	//创建一个流来读取管道内内容，这里逻辑是通过一行一行的读取的
//	reader := bufio.NewReader(stdout)
//	//实时循环读取输出流中的一行内容
//	for {
//		line, err2 := reader.ReadString('\n')
//		if err2 != nil || io.EOF == err2 {
//			break
//		}
//		fmt.Print(line)
//	}
//
//	//等待执行
//	err = oscommand.Wait()
//	if err != nil {
//		fmt.Println(err)
//	}
//
//}

func readLastLines0(filename string, lines int) ([]byte, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// 获取文件大小
	stat, err := file.Stat()
	if err != nil {
		return nil, err
	}

	// 从文件末尾开始读取
	buf := make([]byte, 1024*90)
	start := stat.Size() - int64(len(buf))
	if start < 0 {
		start = 0
	}

	lineCount := 0
	byteCount := 0
	var result []byte

	for lineCount < lines {
		_, err = file.Seek(start, io.SeekStart)
		if err != nil {
			return nil, err
		}

		n, err := file.Read(buf)
		if err != nil && err != io.EOF {
			return nil, err
		}
		byteCount += n

		// 反向查找换行符
		for i := n - 1; i >= 0; i-- {
			if buf[i] == '\n' {
				lineCount++
				if lineCount == lines {
					result = append(buf[i+1:], result...)
					break
				}
			}
		}

		if start == 0 {
			result = append(buf[:n], result...)
			break
		}

		start -= int64(len(buf))
		if start < 0 {
			start = 0
		}
	}

	if byteCount > len(result) {
		byteCount = len(result)
	}

	return bytes.TrimSpace(result[:byteCount]), nil
}

//func readLastLines(filename string, lines int) ([]byte, error) {
//	file, err := os.Open(filename)
//	if err != nil {
//		return nil, err
//	}
//	defer file.Close()
//
//	// 获取文件大小
//	stat, err := file.Stat()
//	if err != nil {
//		return nil, err
//	}
//
//	// 从文件末尾开始读取
//	buf := make([]byte, 1024)
//	start := stat.Size() - int64(len(buf))
//	if start < 0 {
//		start = 0
//	}
//
//	lineCount := 0
//	byteCount := 0
//	var result []byte
//
//	for lineCount < lines {
//		_, err = file.Seek(start, io.SeekStart)
//		if err != nil {
//			return nil, err
//		}
//
//		n, err := file.Read(buf)
//		if err != nil && err != io.EOF {
//			return nil, err
//		}
//		byteCount += n
//
//		// 反向查找换行符
//		for i := n - 1; i >= 0; i-- {
//			if buf[i] == '\n' {
//				lineCount++
//				if lineCount == lines {
//					result = append(buf[i+1:], result...)
//					break
//				}
//			}
//		}
//
//		if start == 0 {
//			result = append(buf[:n], result...)
//			break
//		}
//		lastLineStart := n
//		for i := n - 1; i >= 0; i-- {
//			if buf[i] == '\n' {
//				lineCount++
//				if lineCount > lines {
//					// 只取需要的行
//					result = append(buf[i+1:lastLineStart], result...)
//					break
//				}
//				lastLineStart = i
//			}
//		}
//
//		if lineCount > lines {
//			break
//		}
//
//		// 处理文件开头的情况
//		if start == 0 {
//			result = append(buf[:lastLineStart], result...)
//			break
//		}
//		start -= int64(len(buf))
//		if start < 0 {
//			start = 0
//		}
//	}
//
//	if byteCount > len(result) {
//		byteCount = len(result)
//	}
//
//	return bytes.TrimSpace(result[:byteCount]), nil
//}
//
//func Tail(path string, num int) string {
//	lines := int64(num)
//	file, err := os.Open(path)
//	if err != nil {
//		log.Println("读取文件内容出错了 %v", err)
//		return ""
//	}
//	fileInfo, _ := file.Stat()
//	buf := bufio.NewReader(file)
//	offset := fileInfo.Size() % 8192
//	data := make([]byte, 8192) // 一行的数据
//	totalByte := make([][][]byte, 0)
//	readLines := int64(0)
//	for i := int64(0); i <= fileInfo.Size()/8192; i++ {
//		readByte := make([][]byte, 0) // 读取一页的数据
//		file.Seek(fileInfo.Size()-offset-8192*i, io.SeekStart)
//		data = make([]byte, 8192)
//		n, err := buf.Read(data)
//		if err == io.EOF {
//			if strings.TrimSpace(string(bytes.Trim(data, "\x00"))) != "" {
//				readLines++
//				readByte = append(readByte, data)
//				totalByte = append(totalByte, readByte)
//			}
//			if readLines > lines {
//				break
//			}
//			continue
//		}
//		if err != nil {
//			log.Println("Read file error:", err)
//			return ""
//		}
//		strs := strings.Split(string(data[:n]), "\n")
//		if len(strs) == 1 {
//			b := bytes.Trim([]byte(strs[0]), "\x00")
//			if len(b) == 0 {
//				continue
//			}
//		}
//		if (readLines + int64(len(strs))) > lines {
//			strs = strs[int64(len(strs))-lines+readLines:]
//		}
//		for j := 0; j < len(strs); j++ {
//			readByte = append(readByte, bytes.Trim([]byte(strs[j]+"\n"), "\x00"))
//		}
//		readByte[len(readByte)-1] = bytes.TrimSuffix(readByte[len(readByte)-1], []byte("\n"))
//		totalByte = append(totalByte, readByte)
//		readLines += int64(len(strs))
//
//		if readLines >= lines {
//			break
//		}
//	}
//	totalByte = ReverseByteArray(totalByte)
//	return ByteArrayToString(totalByte)
//}

func Tail(path string, num int) (string, error) {
	lines := int64(num)
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	fileInfo, _ := file.Stat()
	buf := bufio.NewReader(file)
	offset := fileInfo.Size() % 8192
	data := make([]byte, 8192) // 一行的数据
	totalByte := make([][][]byte, 0)
	readLines := int64(0)
	for i := int64(0); i <= fileInfo.Size()/8192; i++ {
		readByte := make([][]byte, 0) // 读取一页的数据
		file.Seek(fileInfo.Size()-offset-8192*i, io.SeekStart)
		data = make([]byte, 8192)
		n, err := buf.Read(data)
		if err == io.EOF {
			if strings.TrimSpace(string(bytes.Trim(data, "\x00"))) != "" {
				readLines++
				readByte = append(readByte, data)
				totalByte = append(totalByte, readByte)
			}
			if readLines > lines {
				break
			}
			continue
		}
		if err != nil {
			return "", err
		}
		strs := strings.Split(string(data[:n]), "\n")
		if len(strs) == 1 {
			b := bytes.Trim([]byte(strs[0]), "\x00")
			if len(b) == 0 {
				continue
			}
		}
		if (readLines + int64(len(strs))) > lines {
			strs = strs[int64(len(strs))-lines+readLines:]
		}
		for j := 0; j < len(strs); j++ {
			readByte = append(readByte, bytes.Trim([]byte(strs[j]+"\n"), "\x00"))
		}
		readByte[len(readByte)-1] = bytes.TrimSuffix(readByte[len(readByte)-1], []byte("\n"))
		totalByte = append(totalByte, readByte)
		readLines += int64(len(strs))

		if readLines >= lines {
			break
		}
	}
	totalByte = ReverseByteArray(totalByte)
	return ByteArrayToString(totalByte), err
}

func ReverseByteArray(s [][][]byte) [][][]byte {
	for from, to := 0, len(s)-1; from < to; from, to = from+1, to-1 {
		s[from], s[to] = s[to], s[from]
	}
	return s
}

func ByteArrayToString(buf [][][]byte) string {
	str := make([]string, 0)
	for _, v := range buf {
		for _, vv := range v {
			str = append(str, string(vv))
		}
	}
	return strings.Join(str, "")
}

func main() {
	//data, err := readLastLines(logPath, 10)
	//if err != nil {
	//	panic(err)
	//}
	//fmt.Printf(string(data))

	fmt.Printf(Tail(logPath, 10))

}
