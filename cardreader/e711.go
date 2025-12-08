package cardreader

import (
	"cardreaderdemo/cardfunc/proto"
	"cardreaderdemo/cardreader/compcd"
	"cardreaderdemo/cardreader/hidpcd"
	"cardreaderdemo/utils"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/gogf/gf/frame/g"
)

type CardReader interface {
	Open() (err error)
	Close() (err error)
	Write(in []byte) (out []byte, err error)
	WriteNoWait(in []byte) (err error)
}

var e711CardReader CardReader

func Open(protoType uint32) (err error) {
	// 通信协议2种:
	// 1 hid 打开Hid设备
	// 0 com 打开串口设备
	if protoType == 1 {
		e711CardReader = new(hidpcd.CardReader_Hid)
	} else if protoType == 0 {
		e711CardReader = new(compcd.CardReader_Com)
	} else {
		err = fmt.Errorf("不支持的协议类型")
		return
	}

	// 执行打开操作
	err = e711CardReader.Open()
	return
}

func Close() (err error) {
	if e711CardReader != nil {
		err = e711CardReader.Close()
	}
	return
}

func Write(in []byte) (out []byte, err error) {
	g.Log().Debugf("# %s", strings.ToUpper(hex.EncodeToString(in)))
	bytOut, err := e711CardReader.Write(in)
	if err != nil {
		return
	}

	// 2. 解析读卡器原始协议为业务数据格式
	res := proto.Bytes2RawPackC2H(bytOut)
	out = res.ToBytes()
	g.Log().Debugf("> %s", strings.ToUpper(hex.EncodeToString(out)))
	return
}

func GetCheckVal(in []byte) (check uint16) {
	check = utils.Crc16(in)
	return
}

func WriteNoWait(in []byte) (err error) {
	g.Log().Debugf("# %s", strings.ToUpper(hex.EncodeToString(in)))
	err = e711CardReader.WriteNoWait(in)
	if err != nil {
		return
	}
	return
}
