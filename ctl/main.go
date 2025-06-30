package main

import (
	"fmt"
	MQTT "github.com/eclipse/paho.mqtt.golang"
	"io"
	"log"
	"os"
	"time"
)

const (
	chunkSize = 1024 * 10 // 10KB 每块
)

var (
	client   MQTT.Client
	deviceId string
	tokenR   MQTT.Token
	topicR   = "" //"/product/JPGI10/device/8232CB" + deviceId + "/cmdResult"

	addr     string
	filePath string
)

func main() {
	if len(os.Args) != 4 {
		fmt.Println("Usage: 输入设备ID [01/02] 本地 或者 远程 类型 [00/01] 本地文件的路径")
		fmt.Println("Example: 01 00 D:\\c.txt")
		os.Exit(1)
	}

	deviceId = os.Args[1]

	filePath = os.Args[3]

	if os.Args[2] == "00" { //本地
		addr = "192.168.8.88"
	} else if os.Args[3] == "01" {
		addr = "mqtt.jupengtech.com"
	}

	println(deviceId, addr, filePath)
	topicR = "/product/JPGI10/device/8232CB" + deviceId + "/cmdResult"

	// 打开要发送的文件
	file, err := os.Open(filePath)
	if err != nil {
		log.Fatalf("无法打开文件: %v", err)
	}
	defer file.Close()

	// MQTT 客户端选项

	opts := MQTT.NewClientOptions().AddBroker("mqtt://" + addr + ":" + "1883").SetClientID("tmp_holle_word_8889996666").
		SetCleanSession(true).
		//SetProtocolVersion(4).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(2 * time.Second).
		SetConnectTimeout(5 * time.Second).
		SetMaxReconnectInterval(10 * time.Second).
		SetKeepAlive(10 * time.Hour).
		SetPingTimeout(1 * time.Second).
		SetUsername("8232CB02").
		SetPassword("})ZclixECzJb!?=Y").
		SetReconnectingHandler(func(client MQTT.Client, options *MQTT.ClientOptions) {
			println("mqtt 重试连接...")
			time.Sleep(time.Second)
		}).
		SetOnConnectHandler(func(client MQTT.Client) {
			println("MQ 连接状态:", client.IsConnectionOpen())

		}).
		SetConnectionLostHandler(func(client MQTT.Client, err error) {
			println("MQ网络连接断开, error %s", err.Error())

		})

	// 创建客户端
	client = MQTT.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		fmt.Printf("连接MQTT代理失败: %v", token.Error())
	}
	defer client.Disconnect(250)

	done := make(chan struct{})

	// 获取文件信息
	fileInfo, err := file.Stat()
	if err != nil {
		log.Fatalf("无法获取文件信息: %v", err)
	}

	fmt.Printf("准备发送文件: %s (大小: %d 字节)\n", filePath, fileInfo.Size())

	// 主题名称，包含文件名
	topic := "/product/JPGI10/device/8232CB" + deviceId + "/byte_start"

	go func() {
		// 订阅主题
		tokenR = client.Subscribe(topicR, 1, func(client MQTT.Client, msg MQTT.Message) {
			fmt.Printf("收到对方消息:%+v", string(msg.Payload()))
			done <- struct{}{}
		})
		tokenR.Wait()

	}()

	time.Sleep(time.Second)

	// 分块读取文件并发布
	buffer := make([]byte, chunkSize)
	var totalSent int64
	chunkNumber := 0

	for {
		bytesRead, err := file.Read(buffer)
		if err != nil && err != io.EOF {
			log.Fatalf("读取文件失败: %v", err)
		}
		if bytesRead == 0 {
			break
		}

		chunkNumber++
		fmt.Printf("\n正在发送块 %d/%d (大小: %d 字节)", chunkNumber, fileInfo.Size()/chunkSize+1, bytesRead)

		// 发布当前块
		if token := client.Publish(topic, 1, false, buffer[:bytesRead]); token.Wait() && token.Error() != nil {
			log.Printf("发布消息失败: %v", token.Error())
			continue
		}

		totalSent += int64(bytesRead)
		fmt.Printf("\r已发送: %d/%d 字节 (%.2f%%)", totalSent, fileInfo.Size(), float64(totalSent)/float64(fileInfo.Size())*100)
	}

	// 发送结束标记
	if token := client.Publish("/product/JPGI10/device/8232CB"+deviceId+"/byte_end", 1,
		false, []byte("END_OF_FILE")); token.Wait() && token.Error() != nil {
		fmt.Printf("发送结束标记失败: %v", token.Error())
	}

	fmt.Printf("\n文件 %s 发送完成，共 %d k字节\n", fileInfo.Name(), totalSent/1024)

	<-done
	client.Unsubscribe(topicR)

}
