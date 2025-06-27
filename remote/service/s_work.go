package service

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"mqrc/remote/config"
	"mqrc/utils/log"
	"mqrc/utils/mq"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func SInit() {

	InitMq()

}

func InitMq() {

	var done chan struct{} = make(chan struct{})

	MqClient, Token, err = mq.NewMqClinet(config.Conf.Mq.User, config.Conf.Mq.PassWord, config.Conf.Mq.Ip,
		strconv.Itoa(config.Conf.Mq.Port), &done)
	if err != nil {
		log.Errorf("Mq Create Client err:%v", err.Error())
		topic := config.Conf.Customer.Guid + "subB"
		MqClient.Unsubscribe(topic)
		time.Sleep(time.Millisecond * 1000)

	} else {
		log.Infof("Mq Create Client success")

		go func(*chan struct{}) {
			for {
				// 订阅主题
				topic := config.Conf.Customer.Guid + "subB"
				TokenSub = MqClient.Subscribe(topic, 1, cmdRunHandler)
				TokenSub.Wait()
				<-done
				MqClient.Unsubscribe(topic)
				log.Debugf("拿到重订阅机会")
			}

		}(&done)

	}

}

// 文件

// 命令

//func RunCmd0() {
//	for cmd := range cmdRun {
//
//		strcmd := strings.Split(cmd, ",")
//		if len(strcmd) == 0 {
//			// pub
//			continue
//		}
//
//		oscommand := exec.Command(strcmd[0], strcmd...)
//		fmt.Println(oscommand.String())
//		stdout, err := oscommand.StdoutPipe()
//		if err != nil {
//			cmdResult <- err.Error()
//			return
//		}
//		//转化命令
//		err = oscommand.Start()
//		if err != nil {
//			cmdResult <- err.Error()
//			return
//		}
//
//		//创建一个流来读取管道内内容，这里逻辑是通过一行一行的读取的
//		reader := bufio.NewReader(stdout)
//		//实时循环读取输出流中的一行内容
//		for {
//			line, err2 := reader.ReadString('\n')
//			if err2 != nil || io.EOF == err2 {
//				break
//			}
//
//			cmdResult <- line
//		}
//
//		//等待执行
//		err = oscommand.Wait()
//		if err != nil {
//			cmdResult <- err.Error()
//		}
//
//	}
//
//}

func pubResuft(r string) {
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

	strcmd := strings.Split(cmd, ",")
	if len(strcmd) == 0 {
		return errors.New("cmd is empty")
	}

	runCmd := append(currCmd, strcmd...)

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
