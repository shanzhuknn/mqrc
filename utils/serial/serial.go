package serial

import (
	"fmt"
	"go.bug.st/serial"
	"sync"
	"time"
)

// Serial 串口结构体
type Serial struct {
	PortName string      //串口名称
	Mode     serial.Mode //串口配置
	Port     serial.Port //串口对象
	Lock     sync.Mutex  //串口锁
}

// NewSerial 串口构造函数
func NewSerial(portName string, baudRate int) Serial {
	//设置波特率
	mode := serial.Mode{
		BaudRate: baudRate,
	}

	//返回实例化的串口结构体
	return Serial{
		PortName: portName,
		Mode:     mode,
		Lock:     sync.Mutex{},
	}
}

// OpenPort 打开对应串口
func (s *Serial) OpenPort() error {
	port, err := serial.Open(s.PortName, &s.Mode) //给定串口名称，串口模式，打开串口
	if err != nil {                               //打开失败
		return err
	}
	s.Port = port //记录打开的串口
	return nil
}

// ResetInputBuffer 清空串口缓存
func (s *Serial) ResetInputBuffer() error {
	err := s.Port.ResetInputBuffer()
	if err != nil {
		return err
	}
	return nil
}

// 往串口发送数据
func (s *Serial) Write(dataBytes []byte) error {
	//发送串口数据
	_, err := s.Port.Write(dataBytes)
	//发送失败
	if err != nil {
		return err
	}
	return nil
}

// 读取串口数据
func (s *Serial) Read() ([]byte, error) {

	buf := make([]byte, 128)
	////若设置了超时时间
	//设置超时时间
	err := s.Port.SetReadTimeout(time.Second)
	if err != nil {
		return nil, fmt.Errorf("serial %[1]s set read timeout fail", s.PortName)
	}

	lens, err := s.Port.Read(buf)
	//读取失败
	if err != nil {
		return nil, err
	}
	//返回读取的数据
	return buf[:lens], nil
}
