package tcp

import (
	"bufio"
	"fmt"
	"net"
	"time"
)

// TCPClient 结构体
type TCPClient struct {
	conn       net.Conn
	serverAddr string
	timeout    time.Duration
}

// NewTCPClient 创建新的TCP客户端实例
func NewTCPClient(serverAddr string, timeout time.Duration) *TCPClient {
	return &TCPClient{
		serverAddr: serverAddr,
		timeout:    timeout,
	}
}

// Connect 连接到TCP服务器
func (c *TCPClient) Connect() error {
	var err error
	c.conn, err = net.Dial("tcp", c.serverAddr)
	if err != nil {
		return fmt.Errorf("连接服务器失败: %v", err)
	}
	return nil
}

// Send 发送数据到服务器
func (c *TCPClient) Send(data string) error {
	if c.conn == nil {
		return fmt.Errorf("未连接到服务器")
	}
	_, err := fmt.Fprintln(c.conn, data)
	if err != nil {
		return fmt.Errorf("发送数据失败: %v", err)
	}
	return nil
}

// Receive 接收服务器响应
func (c *TCPClient) Receive(delim byte) ([]byte, error) {
	if c.conn == nil {
		return nil, fmt.Errorf("未连接到服务器")
	}

	reader := bufio.NewReader(c.conn)

	if delim == 0 { //无截止符
		buf := make([]byte, 512)
		read, err := reader.Read(buf)

		if read == 0 {
			return nil, nil
		}

		if err != nil {
			return nil, err
		}
		return buf[:read], nil
	} else {
		response, err := reader.ReadBytes(delim)
		if err != nil {
			return nil, fmt.Errorf("接收数据失败: %v", err)
		}

		return response, nil
	}

}

// Close 关闭连接
func (c *TCPClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
