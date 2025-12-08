package cardfunc

import (
	"cardreaderdemo/cardfunc/proto"
	"cardreaderdemo/cardreader"
	"cardreaderdemo/mlog"
	"cardreaderdemo/utils"
	"encoding/binary"
	"encoding/hex"
)

func (s *SCardReaderImpl) send2c(slot int, bytin []byte) (bytou []byte, err error) {
	bytData := bytin
	bytOu, err := make([]byte, 0), nil
	// 分包发送
	totalSize := len(bytData)
	packageSize := 54
	offset := uint16(0)
	remainlen := uint16(0)

	count := len(bytData) / packageSize
	remainder := len(bytData) % packageSize

	for i := 0; i < count; i++ {
		offset = uint16(packageSize * i)
		remainlen = uint16(totalSize - int(uint16(packageSize*(i+1))))

		bytIn := packRawPack_Offset(slot, offset, remainlen, bytData[offset:int(offset)+packageSize]) // 打包为原始数据包
		err = cardreader.WriteNoWait(bytIn)                                                           // 发送给读卡器
		if err != nil {
			return
		}
		offset = uint16(packageSize * (i + 1))
		remainlen = uint16(0)
	}
	if remainder > 0 {
		bytIn := packRawPack_Offset(slot, offset, remainlen, bytData[count*packageSize:]) // 打包为原始数据包
		bytOu, err = cardreader.Write(bytIn)                                              // 发送给读卡器
		if err != nil {
			return
		}
	}

	bytBuf := make([]byte, 0)

	out, header := unpackRawPack(bytOu) // 从原始数据包中解出业务包
	if header.RemainLen > 0 {
		mlog.Logger.Debugf("分包接收, header: %+v", header)
	}
	mlog.Logger.Debugf("(slot-%v) > %s", slot, hex.EncodeToString(out))

	bytBuf = append(bytBuf, out...)

	for {
		if header.RemainLen == 0 {
			break
		}
		bytOu, err = s.getRemain(uint16(len(bytBuf)))
		if err != nil {
			return
		}
		out, header = unpackRawPack(bytOu) // 从原始数据包中解出业务包
		mlog.Logger.Debugf("分包接收, header: %+v", header)
		mlog.Logger.Debugf("(slot-%v) > %s", slot, hex.EncodeToString(out))
		bytBuf = append(bytBuf, out...)
	}
	bytou = bytBuf
	return
}

func (s *SCardReaderImpl) getRemain(recivedLen uint16) (bytout []byte, err error) {
	req := proto.GetRemainReq{
		ReaderNumber: s.termNo,
		OffsetLen:    recivedLen,
	}
	bytData := req.ToBytes()                                 // 结构体 -> 字节数组
	macVal, _ := utils.GenMac(bytData)                       // 计算MAC
	bytData = binary.BigEndian.AppendUint32(bytData, macVal) // 追加

	slot := 1
	mlog.Logger.Debugf("(slot-%v) # %s", slot, hex.EncodeToString(bytData))

	bytIn := packRawPack(slot, bytData)   // 打包为原始数据包
	bytOu, err := cardreader.Write(bytIn) // 发送给读卡器
	if err != nil {
		return
	}

	bytout = bytOu
	return
}
