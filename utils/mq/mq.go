package mq

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"io/ioutil"
	"math/rand"
	"mqrc/utils/log"
	"strconv"
	"time"
)

func NewMqClinet(username, password, addr, port string, done *chan struct{}) (mqClinet mqtt.Client, token mqtt.Token, err error) {
	clientId := int(time.Now().Unix())
	opts := mqtt.NewClientOptions().AddBroker("mqtt://" + addr + ":" + port).SetClientID(strconv.Itoa(clientId + rand.Intn(1000))).
		SetCleanSession(true).
		//SetProtocolVersion(4).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(2 * time.Second).
		SetConnectTimeout(60 * time.Second).
		SetMaxReconnectInterval(10 * time.Second).
		SetKeepAlive(10 * time.Hour).
		SetPingTimeout(1 * time.Second).
		SetUsername(username).
		SetPassword(password). //SetDefaultPublishHandler(defaultPubHandler).
		//SetTLSConfig(&tls.Config{}).
		SetReconnectingHandler(func(client mqtt.Client, options *mqtt.ClientOptions) {
			log.Info("mqtt 重试连接...")
			time.Sleep(time.Second)
			//os.Exit(1)
		}).
		SetOnConnectHandler(func(client mqtt.Client) {
			log.Infof("MQ 连接状态： %t", client.IsConnectionOpen())
			if client.IsConnectionOpen() {
				*done <- struct{}{}
			}

		}).
		SetConnectionLostHandler(func(client mqtt.Client, err error) {
			log.Errorf("MQ网络连接断开, error %s", err.Error())
			time.Sleep(time.Second)

		})

	mqClinet = mqtt.NewClient(opts)

	if token = mqClinet.Connect(); token.Wait() && token.Error() != nil {
		log.Error(token.Error())
	}
	return
}

//-----------------------TLS-------------------

func NewMqClinetTls(addr, port, username, password, caCertPath, clientCertPath, clientKeyPath string) (mqClinet mqtt.Client, token mqtt.Token, err error) {
	clientId := strconv.Itoa(int(time.Now().Unix()))

	// 1. 创建 TLS 配置（使用所有三个文件）
	tlsConfig, err := createTLSConfig(caCertPath, clientCertPath, clientKeyPath)
	if err != nil {
		return nil, nil, fmt.Errorf("创建 TLS 配置失败: %v", err)
	}

	// 2. 创建客户端选项
	opts := mqtt.NewClientOptions().
		AddBroker("ssl://" + addr + ":" + port).
		SetClientID(clientId).
		SetCleanSession(true).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(2 * time.Second).
		SetConnectTimeout(5 * time.Second).
		SetMaxReconnectInterval(10 * time.Second).
		SetKeepAlive(10 * time.Hour).
		SetPingTimeout(1 * time.Second).
		SetTLSConfig(tlsConfig).
		SetUsername(username).
		SetPassword(password).
		SetReconnectingHandler(func(client mqtt.Client, options *mqtt.ClientOptions) {
			log.Info("MQTT 重试连接...")
			time.Sleep(time.Second)
		}).
		SetOnConnectHandler(func(client mqtt.Client) {
			log.Infof("MQTT 连接状态: %t", client.IsConnectionOpen())
		}).
		SetConnectionLostHandler(func(client mqtt.Client, err error) {
			log.Errorf("MQTT 网络连接断开, error: %s", err.Error())
		})

	// 3. 创建客户端
	mqClinet = mqtt.NewClient(opts)

	// 4. 连接服务器
	if token = mqClinet.Connect(); token.Wait() && token.Error() != nil {
		return nil, nil, fmt.Errorf("MQTT 连接失败: %v", token.Error())
	}

	return mqClinet, token, nil
}

// createTLSConfig 使用所有三个证书文件
func createTLSConfig(caCertPath, clientCertPath, clientKeyPath string) (*tls.Config, error) {
	// 加载 CA 证书
	caCertPool := x509.NewCertPool()
	caCert, err := ioutil.ReadFile(caCertPath)
	if err != nil {
		return nil, fmt.Errorf("读取 CA 证书失败: %v", err)
	}
	if ok := caCertPool.AppendCertsFromPEM(caCert); !ok {
		return nil, fmt.Errorf("解析 CA 证书失败")
	}

	// 加载客户端证书和私钥
	cert, err := tls.LoadX509KeyPair(clientCertPath, clientKeyPath)
	if err != nil {
		return nil, fmt.Errorf("加载客户端证书和私钥失败: %v", err)
	}

	// 创建 TLS 配置
	tlsConfig := &tls.Config{
		RootCAs:            caCertPool,
		ClientAuth:         tls.RequireAndVerifyClientCert, // 要求客户端证书认证
		Certificates:       []tls.Certificate{cert},
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: false, // 确保验证服务器证书
	}

	return tlsConfig, nil
}
