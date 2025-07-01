package service

import (
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"strconv"
	"strings"
)

var (
	err error

	fileByte  = make([]byte, 0)
	cmdResult []string

	logBytes string
)

var (
	MqClient mqtt.Client
	topicSub = []string{
		0: "byte_start",
		1: "byte_end",
		2: "cmd",
		3: "log",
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

	LoginHandler mqtt.MessageHandler = func(client mqtt.Client, msg mqtt.Message) {
		r := msg.Payload()
		fmt.Printf("Received message: %v\n", string(r))

		line := 30

		v := strings.Split(string(r), " ")

		if len(v) == 2 {
			num, err := strconv.Atoi(strings.TrimSpace(v[1]))
			if err == nil {
				line = num
			}
		}

		logBytes, err = Tail(v[0], line)

		//fmt.Printf("--->Line %d: %s\n", line, logBytes)

		if err != nil {
			pubResuft("-->结果: err-->" + err.Error())
		} else {
			pubResuft("-->结果: [ok]\r\n" + logBytes)
		}

	}
)
