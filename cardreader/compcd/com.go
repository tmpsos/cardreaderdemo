package compcd

import (
	"fmt"
	"io"
	"log"

	"github.com/jacobsa/go-serial/serial"
)

type CardReader_Com struct {
	rwCloser io.ReadWriteCloser
}

func (s *CardReader_Com) Open() (err error) {
	// Set up options.
	options := serial.OpenOptions{
		PortName: "/dev/tty.usbserial-A8008HlV",
		BaudRate: 9600,
		DataBits: 1,
		StopBits: 1,
		// MinimumReadSize: 4,
	}

	// Open the port.
	port, err := serial.Open(options)
	if err != nil {
		log.Fatalf("serial.Open: %v", err)
	}

	s.rwCloser = port
	return
}

func (s *CardReader_Com) Close() (err error) {
	err = s.rwCloser.Close()
	return
}

func (s *CardReader_Com) Write(in []byte) (out []byte, err error) {
	// 1. 处理业务数据为读卡器协议定义的数据包格式
	n, err := s.rwCloser.Write(in)
	if err != nil {
		return
	}
	fmt.Println("com，发送 n=", n)

	// 2. 解析读卡器原始协议为业务数据格式
	buf := make([]byte, 1024)
	nw, err := s.rwCloser.Read(buf)
	if err != nil {
		return
	}
	out = buf[:nw]
	return
}
func (s *CardReader_Com) WriteNoWait(in []byte) (err error) {
	// 1. 处理业务数据为读卡器协议定义的数据包格式
	n, err := s.rwCloser.Write(in)
	if err != nil {
		return
	}
	fmt.Println("com，发送 n=", n)
	return
}
