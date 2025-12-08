package cardfunc

import (
	"cardreaderdemo/cardfunc/proto"
	"cardreaderdemo/utils"
	"encoding/binary"
)

func packRawPack_Offset(slot int, offset, remainlen uint16, in []byte) (ou []byte) {
	// 1. 处理业务数据为读卡器协议定义的数据包格式
	bytIn := make([]byte, 0)
	bytIn = append(bytIn, proto.HeaderH2C{
		Command:   H2CMD_STD_CUSTOM, // 定制命令 0x71  1
		Offset:    offset,           // 偏移长度 2
		Len:       uint16(len(in)),  // 本包长度 2
		RemainLen: remainlen,        // 剩余长度 2
		Chan:      byte(slot),       // 通道号 1
	}.ToBytes()...)
	bytIn = append(bytIn, in...) // 业务数据域
	bytIn = binary.BigEndian.AppendUint16(bytIn, utils.Crc16(bytIn[1:]))
	ou = bytIn
	return
}

func packRawPack(slot int, in []byte) (ou []byte) {
	// 1. 处理业务数据为读卡器协议定义的数据包格式
	bytIn := make([]byte, 0)
	bytIn = append(bytIn, proto.HeaderH2C{
		Command:   H2CMD_STD_CUSTOM, // 定制命令 0x71
		Offset:    0x00,             // 偏移长度
		Len:       uint16(len(in)),  // 本包长度
		RemainLen: 0,                // 剩余长度
		Chan:      byte(slot),       // 通道号
	}.ToBytes()...)
	bytIn = append(bytIn, in...)
	bytIn = binary.BigEndian.AppendUint16(bytIn, utils.Crc16(bytIn[1:]))
	ou = bytIn
	return
}

func unpackRawPack(in []byte) (ou []byte, header *proto.HeaderC2H) {
	// 2. 解析读卡器原始协议为业务数据格式
	res := proto.Bytes2RawPackC2H(in)
	ou = res.Data
	header = &res.Header
	return
}
