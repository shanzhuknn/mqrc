package service

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"mqrc/remote/config"
	"mqrc/utils/log"
	"mqrc/utils/mq"
	"os"
	"os/exec"
	"strconv"
	"time"
)

func SInit() {
	HandlderSet["byte_start"] = byteHandler
	HandlderSet["byte_end"] = FileEndHandler
	HandlderSet["cmd"] = cmdRunHandler
	HandlderSet["log"] = LoginHandler
	InitMq()
}

func InitMq() {
	var done chan struct{} = make(chan struct{})
	MqClient, _, err = mq.NewMqClinet(config.Conf.Mq.User, config.Conf.Mq.PassWord, config.Conf.Mq.Ip,
		strconv.Itoa(config.Conf.Mq.Port), &done)
	if err != nil {
		log.Errorf("Mq Create Client err:%v", err.Error())
	} else {
		log.Infof("Mq Create Client success")
		<-done
		go func(*chan struct{}) {
			for {
				// 订阅主题
				SubScribeRetry()
				log.Debugf("初次订阅完成。")
				<-done
				Unsubscribe()
			}

		}(&done)
	}
}

func Unsubscribe() {
	for _, v := range topicSub {
		MqClient.Unsubscribe(config.Conf.Customer.Guid + v)
		time.Sleep(time.Millisecond * 200)
		log.Debugf("-----| " + v + "-->已解订\r\n")
	}
}

func SubScribeRetry() {
	// 订阅主题
	for _, v := range topicSub {
		for i := 0; i < 5; i++ {
			// 重新订阅
			TokenCmd := MqClient.Subscribe(config.Conf.Customer.Guid+v, 1, HandlderSet[v])
			if TokenCmd.Wait() {
				log.Debugf("-----| " + v + "-->订阅 成功。\r\n")
				break
			}
			log.Debugf("-----| "+v+"-->订阅 失败 第%d次；\r\n", i)
			time.Sleep(time.Millisecond * 1000)
		}
		//time.Sleep(time.Millisecond * 500)
	}
}

func SaveFileToTmp() error {
	// 创建新文件
	filePath := "/tmp/curr.data"
	file, err := os.Create(filePath)
	if err != nil {
		log.Errorf("创建文件失败: %v\n", err)

		return err
	}
	defer file.Close()

	// 写入字节流
	bytesWritten, err := file.Write(fileByte)
	if err != nil {
		log.Errorf("写入文件失败: %v\n", err)
		return err
	} else {
		log.Errorf("成功写入 %d 字节到文件 %s\n", bytesWritten, filePath)
	}

	fileByte = make([]byte, 0)
	return nil

}

//----------------------run----------------------------------------------------------

func pubResuft(r string) {
	log.Debugf("pub:%s", config.Conf.Customer.Guid+"cmdResult")
	if vToken := MqClient.Publish(config.Conf.Customer.Guid+"cmdResult", 0, false, "---------------->Back->msg:"+r); vToken.Wait() && vToken.Error() != nil {
		log.Error("发布消息失败")
		return
	} else {
		log.Debug("已发布 结果 消息；")
	}

}

func RunCmd(cmd string) error {

	var (
		currCmd []string
	)
	cmdResult = []string{}

	currCmd = append(currCmd, "/bin/bash")
	currCmd = append(currCmd, "-c")

	//strcmd := strings.Split(cmd, ",")
	if len(cmd) == 0 {
		return errors.New("cmd is empty")
	}

	runCmd := append(currCmd, cmd)

	oscommand := exec.Command(runCmd[0], runCmd[1:]...)
	fmt.Println(oscommand.String())
	stdout, err := oscommand.StdoutPipe()
	if err != nil {
		return err
	}
	//转化命令
	err = oscommand.Start()
	if err != nil {
		return err
	}

	//创建一个流来读取管道内内容，这里逻辑是通过一行一行的读取的
	reader := bufio.NewReader(stdout)

	cmdResult = append(cmdResult, "\n")

	//实时循环读取输出流中的一行内容
	for {
		line, err2 := reader.ReadString('\n')
		if err2 != nil || io.EOF == err2 {
			break
		}
		cmdResult = append(cmdResult, line)
	}

	//等待执行完成
	err = oscommand.Wait()
	if err != nil {
		return err
	} else {
		return nil
	}
}
