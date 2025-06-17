package main

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
)

func main() {
	oscommand := exec.Command("/bin/bash", "-c", "cd /home/lirm/ && ls") //成功
	stdout, err := oscommand.StdoutPipe()
	if err != nil {
		fmt.Println(err)
		return
	}
	//转化命令
	err = oscommand.Start()
	if err != nil {
		fmt.Println(err)
		return
	}

	//创建一个流来读取管道内内容，这里逻辑是通过一行一行的读取的
	reader := bufio.NewReader(stdout)
	//实时循环读取输出流中的一行内容
	for {
		line, err2 := reader.ReadString('\n')
		if err2 != nil || io.EOF == err2 {
			break
		}
		fmt.Print(line)
	}

	//等待执行
	err = oscommand.Wait()
	if err != nil {
		fmt.Println(err)
	}

}
