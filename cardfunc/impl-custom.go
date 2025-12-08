package cardfunc

import (
	"cardreaderdemo/algorithm"
	"cardreaderdemo/cardfunc/pls"
	"cardreaderdemo/cardfunc/proto"
	"cardreaderdemo/client/v8client/model"
	"cardreaderdemo/mlog"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

// 设置参数,平台下发
func (s *SCardReaderImpl) SetParamStr(reqstr, mac string) (res *proto.SetParamRes, err error) {
	bytReaderNumber, _ := hex.DecodeString(s.termNo)
	nMac, err := strconv.ParseUint(mac, 16, 32)
	if err != nil {
		return
	}

	bytIn := make([]byte, 0)
	bytIn = append(bytIn, 0x30)
	bytIn = append(bytIn, 0x00)
	bytIn = append(bytIn, bytReaderNumber[:]...)

	bytCipher, err := hex.DecodeString(reqstr)
	if err != nil {
		return
	}

	mlog.Logger.Infof("参数密文: %s", hex.EncodeToString(bytCipher))
	bytIn = append(bytIn, bytCipher...)
	bytIn = binary.BigEndian.AppendUint32(bytIn, uint32(nMac))

	slot := 1
	mlog.Logger.Infof("(slot-%v) # %s", slot, strings.ToUpper(hex.EncodeToString(bytIn)))

	out, err := s.send2c(slot, bytIn)
	if err != nil {
		return
	}
	mlog.Logger.Infof("(slot-%v) > %s", slot, strings.ToUpper(hex.EncodeToString(out)))

	res, err = proto.Bytes2SetParamRes(out, 0b00110000) // 解析应答数据
	if err != nil {
		return
	}
	s.param = &proto.SetParamReq{
		EncryptFlag: 0b00110000,
	}
	return
}

// 设置参数
func (s *SCardReaderImpl) SetParam(req *proto.SetParamReq) (res *proto.SetParamRes, err error) {
	bytData, err := req.ToBytes() // 结构体 -> 字节数组
	if err != nil {
		return
	}
	slot := 1
	mlog.Logger.Infof("(slot-%v) # %s", slot, strings.ToUpper(hex.EncodeToString(bytData)))

	out, err := s.send2c(slot, bytData)
	if err != nil {
		return
	}
	mlog.Logger.Infof("(slot-%v) > %s", slot, strings.ToUpper(hex.EncodeToString(out)))

	res, err = proto.Bytes2SetParamRes(out, req.EncryptFlag) // 解析应答数据
	if err != nil {
		return
	}
	s.param = req
	return
}

// 寻卡
func (s *SCardReaderImpl) FindCard(req *proto.FindCardReq, decryptFunc pls.DecrytFunc) (res *proto.FindCardRes, err error) {
	bytData := req.ToBytes(s.param.EncryptFlag) // 结构体 -> 字节数组

	slot := 1
	mlog.Logger.Infof("(slot-%v) # %s", slot, strings.ToUpper(hex.EncodeToString(bytData)))
	out, err := s.send2c(slot, bytData)
	if err != nil {
		return
	}
	mlog.Logger.Infof("(slot-%v) > %s", slot, strings.ToUpper(hex.EncodeToString(out)))

	res, err = proto.Bytes2FindCardRes(out, s.param.EncryptFlag, decryptFunc) // 解析应答数据
	if err != nil {
		return
	}
	return
}

// 读卡
func (s *SCardReaderImpl) GetUserCheckInfo(req *proto.GetUserCheckInfoReq, decryptFunc pls.UserInfoDecrytFunc) (res *proto.GetUserCheckInfoRes, sres *model.GetIdentityInfoRes, err error) {
	bytData := req.ToBytes(s.param.EncryptFlag) // 结构体 -> 字节数组

	slot := 1
	mlog.Logger.Infof("(slot-%v) # %s", slot, strings.ToUpper(hex.EncodeToString(bytData)))
	out, err := s.send2c(slot, bytData)
	if err != nil {
		return
	}
	mlog.Logger.Infof("(slot-%v) > %s", slot, strings.ToUpper(hex.EncodeToString(out)))

	res, sres, err = proto.Bytes2GetUserCheckInfoRes(out, s.param.EncryptFlag, decryptFunc) // 解析应答数据
	if err != nil {
		return
	}
	if res.Rcode != 0x9000 {
		err = fmt.Errorf("%v", error_map[int(res.Rcode)])
		return
	}
	return
}

func (s *SCardReaderImpl) GetPayCheckInfo(req *proto.GetPayCheckInfoReq, decryptFunc pls.PayInfoDecrytFunc) (res *proto.GetPayCheckInfoRes, sres *model.GetTransactionInfoRes, err error) {
	if len(req.ReaderNumber) != 12 {
		err = fmt.Errorf("终端编号不正确")
		return
	}
	if len(req.Tradeid) > 64 {
		err = fmt.Errorf("交易流水号长度不能超过64")
		return
	}
	if len(req.Tradeid) != 64 {
		req.Tradeid = algorithm.StrPad(req.Tradeid, 64, "0", "RIGHT")
	}
	bytData := req.ToBytes(s.param.EncryptFlag) // 结构体 -> 字节数组

	slot := 1
	mlog.Logger.Infof("(slot-%v) # %s", slot, strings.ToUpper(hex.EncodeToString(bytData)))
	out, err := s.send2c(slot, bytData)
	if err != nil {
		return
	}
	mlog.Logger.Infof("(slot-%v) > %s", slot, strings.ToUpper(hex.EncodeToString(out)))

	res, sres, err = proto.Bytes2GetPayCheckInfoRes(out, s.param.EncryptFlag, decryptFunc) // 解析应答数据
	if err != nil {
		return
	}
	if res.Rcode != 0x9000 {
		err = fmt.Errorf("%v", error_map[int(res.Rcode)])
		return
	}
	return
}

func (s *SCardReaderImpl) GetTermNo() (termNo string, err error) {
	bytData := []byte{0x01}

	slot := 2
	mlog.Logger.Infof("(slot-%v) # %s", slot, strings.ToUpper(hex.EncodeToString(bytData)))
	out, err := s.send2c(slot, bytData)
	if err != nil {
		return
	}
	mlog.Logger.Infof("(slot-%v) > %s", slot, strings.ToUpper(hex.EncodeToString(out)))

	if out[0] != 0x81 {
		err = fmt.Errorf("pcd return invalid subcmd")
		return
	}
	termNo = strings.ToUpper(hex.EncodeToString(out[1:]))
	if termNo == "000000000000" {
		err = fmt.Errorf("not found sam card")
		return
	}
	return
}
