package service

import (
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"strings"
)

var (
	err error

	fileByte  = make([]byte, 0)
	cmdResult []string
)

var (
	MqClient mqtt.Client
	topicSub = []string{
		0: "byte_start",
		1: "byte_end",
		2: "cmd",
	}
	HandlderSet = make(map[string]mqtt.MessageHandler)
)

var (
	cmdRunHandler mqtt.MessageHandler = func(client mqtt.Client, msg mqtt.Message) {

		r := msg.Payload()

		fmt.Printf("Received message: %+v\n", string(r))

		// 调用 执行
		err := RunCmd(string(r))
		if err != nil {
			pubResuft("-->结果: err-->" + err.Error())
		} else {
			pubResuft("-->结果: [Ok]-------------" + strings.Join(cmdResult, ""))
		}

	}

	byteHandler mqtt.MessageHandler = func(client mqtt.Client, msg mqtt.Message) {

		r := msg.Payload()

		fmt.Printf("Received message: %v\n", len(r))

		fileByte = append(fileByte, r...)

	}

	FileEndHandler mqtt.MessageHandler = func(client mqtt.Client, msg mqtt.Message) {
		err := SaveFileToTmp()
		if err != nil {
			pubResuft("-->结果: err-->" + err.Error())
		} else {
			pubResuft("-->结果: 文件接收成功[ok]")
		}
	}
)
