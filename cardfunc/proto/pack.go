package proto

import (
	"cardreaderdemo/utils"
	"encoding/binary"
)

type RawPackH2C struct {
	Header HeaderH2C `json:"header"` // 报文头
	Data   []byte    `json:"data"`   // 报文数据 <=55字节
	Check  uint16    `json:"check"`  // 校验 CRC 2字节
}

func (s RawPackH2C) ToBytes() (out []byte) {
	if int(s.Header.Len) != len(s.Data) {
		return
	}
	out = make([]byte, 0)
	out = append(out, s.Header.ToBytes()...)
	out = append(out, s.Data...)

	checkVal := utils.Crc16(out)
	out = binary.BigEndian.AppendUint16(out, checkVal)
	return
}

type HeaderH2C struct {
	Command   byte   `json:"command"`    // 报文命令 0x71
	Offset    uint16 `json:"offset"`     // 偏移长度 2字节
	Len       uint16 `json:"len"`        // 本包长度 2字节
	RemainLen uint16 `json:"remain_len"` // 剩余长度 2字节
	Chan      byte   `json:"chan"`       // 通道号 1字节
}

func (s HeaderH2C) ToBytes() (out []byte) {
	out = make([]byte, 0)
	out = append(out, 0x00)
	out = append(out, s.Command)
	out = binary.BigEndian.AppendUint16(out, s.Offset)
	out = binary.BigEndian.AppendUint16(out, s.Len)
	out = binary.BigEndian.AppendUint16(out, s.RemainLen)
	out = append(out, s.Chan)
	return
}

type RawPackC2H struct {
	Header HeaderC2H `json:"header"` // 报文头 7字节
	Data   []byte    `json:"data"`   // 报文数据 <=55字节
	Check  uint16    `json:"check"`  // 校验 CRC 2字节
}

func (s RawPackC2H) ToBytes() (out []byte) {
	out = make([]byte, 0)
	out = append(out, s.Header.ToBytes()...)
	out = append(out, s.Data...)
	out = binary.BigEndian.AppendUint16(out, s.Check)
	return
}

func Bytes2RawPackC2H(in []byte) (out *RawPackC2H) {
	out = &RawPackC2H{
		Header: *Bytes2HeaderC2H(in),
	}
	out.Data = in[7 : 7+out.Header.Len]
	out.Check = utils.Crc16(in[:7+len(out.Data)])
	return
}

// 7字节
type HeaderC2H struct {
	Chan      byte   `json:"chan"`       // 通道号 1
	Offset    uint16 `json:"offset"`     // 偏移长度 2
	Len       uint16 `json:"len"`        // 本包长度2
	RemainLen uint16 `json:"remain_len"` // 剩余长度 2
}

func (s HeaderC2H) ToBytes() (out []byte) {
	out = make([]byte, 0)
	out = append(out, s.Chan)
	out = binary.BigEndian.AppendUint16(out, s.Offset)
	out = binary.BigEndian.AppendUint16(out, s.Len)
	out = binary.BigEndian.AppendUint16(out, s.RemainLen)
	return
}

func Bytes2HeaderC2H(in []byte) (out *HeaderC2H) {
	out = &HeaderC2H{
		Chan:      in[0],
		Offset:    binary.BigEndian.Uint16(in[1:3]),
		Len:       binary.BigEndian.Uint16(in[3:5]),
		RemainLen: binary.BigEndian.Uint16(in[5:7]),
	}
	return
}
