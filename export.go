package main

import "C"
import (
	"cardreaderdemo/api"
	"cardreaderdemo/cardfunc/proto"
	"cardreaderdemo/utils"
	"encoding/hex"
	"fmt"
	"time"
	"unsafe"
)

var (
	m_cardreader      api.CardfuncApi
	m_readerNumber    string
	m_isOpen          bool
	m_isPlatConnected bool
)

// 设置客户端, 超时时间单位:毫秒
//
//export ncp_seturl
func ncp_seturl(url *C.char, clientid *C.char, secretid *C.char, cryptkey *C.char, merchantno *C.char, poscode *C.char, timeout int32) (ret C.int) {
	m_isPlatConnected = false
	err := m_cardreader.SetClient(param.ServerUrl, param.Clientid, param.Secretid, param.Cryptkey,
		param.Merchantno, param.Poscode, param.Timeout)
	if err != nil {
		ret = C.int(101)
		return
	}
	ret = C.int(0)
	return
}

// 打开读卡器, 参数 0 串口 1 USB口, 返回 读卡器编号6字节
//
//export ncp_open
func ncp_open(prototype C.int, readerNumber *C.char) (ret C.int) {
	if m_cardreader == nil {
		m_cardreader = api.New()
	}

	// 连接读卡器
	readerNo, err := m_cardreader.Open(&proto.OpenReq{
		ProtoType: uint32(prototype), // hid读卡器
	})
	if err != nil {
		ret = -1
		return
	}

	m_readerNumber = readerNo

	bytOut := []byte(readerNo)
	bytOutStr := (*[1024]byte)(unsafe.Pointer(readerNumber))
	copy((*bytOutStr)[:12], bytOut)

	m_isOpen = true

	ret = 0
	return
}

// 关闭读卡器
//
//export ncp_close
func ncp_close() {
	m_isOpen = false
}

// ----------- 清华定制 -----------------
// 读卡器版本，缓冲区长度必须大于10字节
//
//export ncp_getpcdver
func ncp_getpcdver(ver *C.char) (ret C.int) {
	if !m_isOpen {
		ret = 101
		return
	}

	version, err := m_cardreader.GetPcdVer()
	if err != nil {
		ret = 103
		return
	}
	bytVersion := []byte(version)
	copy((*(*[1024]byte)(unsafe.Pointer(ver)))[:len(bytVersion)], bytVersion)
	(*(*[1024]byte)(unsafe.Pointer(ver)))[len(bytVersion)] = 0

	return
}

// 从平台申请读卡器参数并设置读卡器
//
//export ncp_setparambyplat
func ncp_setparambyplat() (ret C.int) {
	err := m_cardreader.SetParamByPlat()
	if err != nil {
		ret = 101
		return
	}
	return
}

// 寻卡, 返回 卡物理号4字节 应用序列号10字节 SAK1字节
//
//export ncp_findcard
func ncp_findcard(snr *C.int, asn *C.char, sak *C.int) (ret C.int) {
	// 寻卡
	findRes, err := m_cardreader.FindCard(&proto.FindCardReq{
		ReaderNumber: m_readerNumber, // 应该使用Copy
	})
	if err != nil {
		ret = 102
		return
	}

	*snr = C.int(findRes.Snr)
	copy((*(*[1024]byte)(unsafe.Pointer(asn)))[:10], []byte(findRes.Asn))
	*sak = C.int(findRes.Sak)
	ret = 0
	return
}

// 核身
//
//export ncp_verifyid
func ncp_verifyid(snr C.int, idserial *C.char, username *C.char, cardno *C.char, cardsysno *C.char) (ret C.int) {
	// 读卡得到身份信息密文
	readRes, _, err := m_cardreader.GetUserCheckInfo(&proto.GetUserCheckInfoReq{
		ReaderNumber: m_readerNumber,
		Snr:          uint32(snr),
		OptTime:      time.Now().Format("20060102150405"),
	})
	if err != nil {
		ret = 104
		return
	}
	fmt.Printf("身份验证信息, %+v\n", readRes)

	ret = 0
	return
}

// 扣费
//
//export ncp_pay
func ncp_pay(snr C.int, tradeid *C.char, optAmount C.int, optTime *C.char) (ret C.int) {
	sTradeid := C.GoString(tradeid)
	payParam := &proto.GetPayCheckInfoReq{
		ReaderNumber: m_readerNumber,
		Snr:          uint32(snr),
		Tradeid:      hex.EncodeToString(utils.Str2GbkBytes(sTradeid)), // 交易流水号 32字节
		OptAmount:    uint32(optAmount),                                // 交易金额
		OptTime:      time.Now().Format("20060102150405"),              // "20060102150405",                                                   //    time.Now().Format("20060102150405"),
	}
	_, chargeRes, err := m_cardreader.GetPayCheckInfo(payParam)
	if err != nil {
		ret = 101
		return
	}
	fmt.Printf("--> 交易验证信息, %+v\n", chargeRes)
	return
}

// 连接卡片 1 非接触卡槽 2 or 3 内部卡槽 0 扩展卡槽
//
//export ncp_connect
func ncp_connect(slot C.int, pAts *C.char) (ret C.int) {
	if !m_isOpen {
		ret = 101
		return
	}

	sats, err := m_cardreader.Connect(int(slot))
	if err != nil {
		ret = 102
		return
	}
	bytOut := []byte(sats)
	copy((*(*[1024]byte)(unsafe.Pointer(pAts)))[:len(bytOut)], bytOut)
	(*(*[1024]byte)(unsafe.Pointer(pAts)))[len(bytOut)] = 0
	return
}

// 断开卡片 1 非接触卡槽 2 or 3 内部卡槽 0 扩展卡槽
//
//export ncp_disconnect
func ncp_disconnect(slot C.int) {
	m_cardreader.Connect(int(slot))
}

// 向指定卡槽发送APDU指令
//
//export ncp_sendapdu
func ncp_sendapdu(slot C.int, sin *C.char, sou *C.char) (ret C.int) {
	ret = -1
	return
}

// 向读卡器发送控制指令
//
//export ncp_sendctrl
func ncp_sendctrl(slot C.int, sin *C.char, sou *C.char) (ret C.int) {
	ret = -1
	return
}
