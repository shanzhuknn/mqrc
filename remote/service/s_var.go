package service

import (
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"strings"
)

var (
	MqClient mqtt.Client
	Token    mqtt.Token
	err      error
	//cmdRun    = make(chan string, 1)
	//cmdResult = make(chan string, 1)
	TokenSub mqtt.Token

	cmdResult []string

	cmdRunHandler mqtt.MessageHandler = func(client mqtt.Client, msg mqtt.Message) {

		r := msg.Payload()

		fmt.Printf("Received message: %+v\n", string(r))

		//cmdRun <- string(r)

		// 调用 执行
		err := RunCmd(string(r))
		if err != nil {
			pubResuft("-->结果: err-->" + err.Error())
			return
		} else {
			pubResuft("-->结果: [Ok]-------------" + strings.Join(cmdResult, ""))
		}

		// 发布 执行 结果

	}
)
