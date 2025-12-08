package cardfunc

import (
	"cardreaderdemo/cardfunc/proto"
	"cardreaderdemo/cardreader"
	"cardreaderdemo/mlog"
	"cardreaderdemo/utils"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"
)

var sCardReader SCardReaderImpl

// 智能卡读卡器
type SCardReaderImpl struct {
	termNo string // 读卡器编号,6字节
	param  *proto.SetParamReq
}

func (s *SCardReaderImpl) Open(req *proto.OpenReq) (res *proto.OpenRes, err error) {
	err = cardreader.Open(req.ProtoType)
	if err != nil {
		return
	}
	termNo, err := sCardReader.GetTermNo()
	if err == nil {
		res = &proto.OpenRes{
			ReaderNumber: termNo,
		}
		s.termNo = termNo
		return
	}
	err = nil
	return
}

func (s *SCardReaderImpl) Close() (err error) {
	err = cardreader.Close()
	return
}

func (s *SCardReaderImpl) Connect(slot int) (ats string, err error) {
	bytIn := make([]byte, 0)
	bytIn = append(bytIn, proto.HeaderH2C{
		Command:   H2CMD_STD_ICCPOWERON,
		Offset:    0x00,       // 偏移长度
		Len:       0,          // 本包长度
		RemainLen: 0,          // 剩余长度
		Chan:      byte(slot), // 通道号
	}.ToBytes()...)

	bytData := bytIn
	mlog.Logger.Infof("(slot-%v) # %s", slot, strings.ToUpper(hex.EncodeToString(bytData)))
	bytOu, err := cardreader.Write(bytData)
	if err != nil {
		return
	}
	checkVal := binary.BigEndian.Uint16(bytOu[len(bytOu)-2:])

	// 验证校验值
	checkVal_new := utils.Crc16(bytOu[:len(bytOu)-2])
	if checkVal != checkVal_new {
		err = fmt.Errorf("checkval is invalid")
		return
	}
	bytOut, _ := unpackRawPack(bytOu) // 从原始数据包中解出业务包

	out := hex.EncodeToString(bytOut[:len(bytOut)-2])
	out = strings.ToUpper(out)
	mlog.Logger.Infof("(slot-%v) > %s", slot, out)

	sw := hex.EncodeToString(bytOut[len(bytOut)-2:])
	if sw != "9000" {
		err = fmt.Errorf("非9000, %v", sw)
		return
	}
	res := hex.EncodeToString(bytOut[:len(bytOut)-2])
	ats = strings.ToUpper(res)
	return
}

func (s *SCardReaderImpl) DisConnect(slot int) (err error) {
	bytIn := make([]byte, 0)
	bytIn = append(bytIn, proto.HeaderH2C{
		Command:   H2CMD_STD_ICCPOWEROFF,
		Offset:    0x00,       // 偏移长度
		Len:       0,          // 本包长度
		RemainLen: 0,          // 剩余长度
		Chan:      byte(slot), // 通道号
	}.ToBytes()...)
	bytData := bytIn
	mlog.Logger.Infof("(slot-%v) # %s", slot, strings.ToUpper(hex.EncodeToString(bytData)))
	out, err := cardreader.Write(bytData)
	if err != nil {
		return
	}
	mlog.Logger.Infof("(slot-%v) > %s", slot, strings.ToUpper(hex.EncodeToString(out)))

	sw := hex.EncodeToString(out[len(out)-2:])
	if sw != "9000" {
		err = fmt.Errorf("非9000, %v", sw)
		return
	}
	return
}

func (s *SCardReaderImpl) SendCtrlCmd(slot int, cmd string) (out string, err error) {
	mlog.Logger.Infof("ctl (slot-%v) # %s", slot, cmd)
	bytIn := make([]byte, 0)
	bytIn = append(bytIn, proto.HeaderH2C{
		Command:   H2CMD_STD_ESCAPE,
		Offset:    0x00,                   // 偏移长度
		Len:       uint16(len(cmd)/2) + 3, // 本包长度
		RemainLen: 0,                      // 剩余长度
		Chan:      byte(slot),             // 通道号
	}.ToBytes()...)
	bytCmd, _ := hex.DecodeString(cmd)
	bytIn = append(bytIn, bytCmd...)
	bytIn = binary.BigEndian.AppendUint16(bytIn, utils.Crc16(bytCmd))

	bytOu, err := cardreader.Write(bytIn) // 发送给读卡器
	if err != nil {
		return
	}
	if len(bytOu) < 2 {
		err = fmt.Errorf("pcd data invalid,len=%d, %s", len(bytOu), hex.EncodeToString(bytOu))
		return
	}
	bytOut, _ := unpackRawPack(bytOu) // 从原始数据包中解出业务包

	out = hex.EncodeToString(bytOut)
	out = strings.ToUpper(out)
	mlog.Logger.Infof("ctl (slot-%v) > %s", slot, out)
	return
}

func (s *SCardReaderImpl) SendApdu(slot int, cmd string) (out string, err error) {
	mlog.Logger.Infof("(slot-%v) # %s", slot, cmd)
	bytIn := make([]byte, 0)
	bytIn = append(bytIn, proto.HeaderH2C{
		Command:   H2CMD_STD_XFRBLOCK,
		Offset:    0x00,                   // 偏移长度
		Len:       uint16(len(cmd)/2) + 3, // 本包长度
		RemainLen: 0,                      // 剩余长度
		Chan:      byte(slot),             // 通道号
	}.ToBytes()...)
	bytCmd, _ := hex.DecodeString(cmd)
	bytIn = append(bytIn, bytCmd...)
	bytIn = binary.BigEndian.AppendUint16(bytIn, utils.Crc16(bytCmd))

	bytOu, err := cardreader.Write(bytIn) // 发送给读卡器
	if err != nil {
		return
	}
	checkVal := binary.BigEndian.Uint16(bytOu[len(bytOu)-2:])

	// 验证校验值
	checkVal_new := utils.Crc16(bytOu[:len(bytOu)-2])
	if checkVal != checkVal_new {
		err = fmt.Errorf("checkval is invalid")
		return
	}
	bytOut, _ := unpackRawPack(bytOu) // 从原始数据包中解出业务包

	checkVal = binary.BigEndian.Uint16(bytOut[len(bytOut)-2:])
	checkVal_new = utils.Crc16(bytOut[:len(bytOut)-2])
	if checkVal != checkVal_new {
		err = fmt.Errorf("apdu checkval is invalid")
		return
	}

	out = hex.EncodeToString(bytOut[:len(bytOut)-2])
	out = strings.ToUpper(out)
	mlog.Logger.Infof("(slot-%v) > %s", slot, out)
	return
}
