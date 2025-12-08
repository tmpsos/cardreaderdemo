package proto

import (
	"cardreaderdemo/cardfunc/pls"
	"cardreaderdemo/client/v8client/model"
	"cardreaderdemo/mlog"
	"cardreaderdemo/utils"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"
)

// RS232串口，波特率9600bps，1位起始位，1位停止位，无校验。
// USB接口不低于USB2.0， 读卡器设备类型为HID，E711读卡器为从机；
type OpenReq struct {
	ProtoType uint32 `json:"proto_type"` // 读卡器类型 00 串口 01 HID协议
}

type OpenRes struct {
	ReaderNumber string `json:"reader_number"` // READER_NUMBER	Hex	6	读卡器编号，使用psam卡ID做读卡器编号
}

type SetParamReq struct {
	AlgFlag          byte   `json:"alg_flag"`           // ALG_FLAG	Hex	1	算法标识: 0-3des, 1-国密
	ReaderNumber     string `json:"reader_number"`      // READER_NUMBER	Hex	6	读卡器编号，使用psam卡ID做读卡器编号
	EncryptFlag      byte   `json:"encrypt_flag"`       // ENCRYPT_FLAG	Hex	 控制位：Bit7：主机报文关键数据是否加密， 1-加密， 0-不加密；Bit6：主机报文MAC是否计算，1-计算MAC， 0-不计算MAC；Bit5：从机报文关键数据是否加密， 1-加密， 0-不加密； Bit4：从机报文MAC是否计算，1-计算MAC，0-不计算MAC Bit3 – Bit0 ：保留，暂不使用。
	EncryptKey       uint16 `json:"encrypt_key"`        // ENCRYPTKEY	Hex	2	报文加解密密钥索引
	VarfactorFlag    byte   `json:"varfactor_flag"`     // VARFACTOR_FLAG	Hex	1	加解密分散因子使用方法: 0-使用下发的分散因子, 1-使用ASN分散;
	Varfactor        string `json:"varfactor"`          // VAR_FACTOR	Hex	8	加解密分散因子
	MacEncryptKey    uint16 `json:"mac_encrypt_key"`    // MAC_ENCRYPTKEY	Hex	2	计算MAC密钥索引
	MacVarfactorFlag byte   `json:"mac_varfactor_flag"` // MAC_VARFACTOR_FLAG	Hex	1	MAC分散因子使用方法: 0-使用下发的分散因子, 1-使用ASN分散;
	MacVarFactor     string `json:"mac_var_factor"`     // MAC_VAR_FACTOR	Hex	8	计算MAC分散因子
	Time             string `json:"time"`               // TIME	BCD	7	时间，YYYYMMDDHHmmSS，年月日时分秒
	Ret              string `json:"ret"`                // 2字节
	Mac              uint32 `json:"mac"`                // MAC Hex 4 READER_NUMBER 、RCODE 字段进行 3DES 或 国密计算， 产生 MAC
}

func (s SetParamReq) ToBytes() (out []byte, err error) {
	bytReaderNumber, _ := hex.DecodeString(s.ReaderNumber)
	bytVarfactor, _ := hex.DecodeString(s.Varfactor)
	bytMacVarFactor, _ := hex.DecodeString(s.MacVarFactor)
	bytTime, _ := hex.DecodeString(s.Time)
	bytRet, _ := hex.DecodeString(s.Ret)

	out = make([]byte, 0)
	out = append(out, 0x30)
	out = append(out, s.AlgFlag)
	out = append(out, bytReaderNumber[:]...)

	bytData := make([]byte, 0)
	bytData = append(bytData, s.EncryptFlag)
	bytData = binary.BigEndian.AppendUint16(bytData, s.EncryptKey)
	bytData = append(bytData, s.VarfactorFlag)
	bytData = append(bytData, bytVarfactor[:]...)
	bytData = binary.BigEndian.AppendUint16(bytData, s.MacEncryptKey)
	bytData = append(bytData, s.MacVarfactorFlag)
	bytData = append(bytData, bytMacVarFactor[:]...)
	bytData = append(bytData, bytTime[:]...)
	bytData = append(bytData, bytRet[:]...)

	// mlog.Logger.Infof("参数明文: %s", hex.EncodeToString(bytData))
	bytCipher, err := pls.Param_Decrypt(bytData)
	if err != nil {
		return
	}
	mlog.Logger.Infof("参数密文: %s", hex.EncodeToString(bytCipher))
	out = append(out, bytCipher...)
	s.Mac, err = pls.Param_GenMac(out[1:], s.EncryptFlag)
	if err != nil {
		return
	}

	out = binary.BigEndian.AppendUint32(out, s.Mac)

	return
}

type SetParamRes struct {
	ReaderNumber [6]byte `json:"reader_number"` // READER_NUMBER	Hex	6	读卡器编号，使用psam卡ID做读卡器编号
	Rcode        uint16  `json:"rcode"`         // RCODE	Hex	2	结果： 0x9000-成功获取配置数据， 其他值-错误，未获取数据；0x0002-报文CRC校验错误；0x0003-报文数据MAC校验错误；
	Mac          uint32  `json:"mac"`           // MAC Hex 4 READER_NUMBER 、RCODE 字段进行 3DES 或 国密计算， 产生 MAC
}

func Bytes2SetParamRes(in []byte, flag byte) (out *SetParamRes, err error) {
	if len(in) == 0 {
		err = fmt.Errorf("return data is nil")
		return
	}
	if in[0] != 0xb0 {
		err = fmt.Errorf("return subcmd invalid, %v", in[0])
		return
	}
	out = &SetParamRes{}
	copy(out.ReaderNumber[:], in[1:7])
	out.Rcode = binary.BigEndian.Uint16(in[7:9])
	if out.Rcode == 0x9000 && len(in) > 9 {
		// out.Mac = binary.BigEndian.Uint32(in[9:13])
		// b, errPanic := pls.Param_CheckMac(in[1:9], out.Mac, flag)
		// if errPanic != nil {
		// 	return
		// }
		// if !b {
		// 	err = fmt.Errorf("mac invalid")
		// 	return
		// }
	}

	return
}

type FindCardReq struct {
	ReaderNumber string `json:"reader_number"` // READER_NUMBER	Hex	6	读卡器编号，使用psam卡ID做读卡器编号
}

func (s FindCardReq) ToBytes(flag byte) (out []byte) {
	bytTermNo, _ := hex.DecodeString(s.ReaderNumber)
	out = make([]byte, 0)
	out = append(out, 0x11)
	out = append(out, bytTermNo...)
	return
}

type FindCardRes struct {
	ReaderNumber string `json:"reader_number"` // READER_NUMBER	Hex	6	读卡器编号，使用psam卡ID做读卡器编号
	Rcode        byte   `json:"rcode"`         // RCODE	Hex	1	寻卡命令结果：0x00-无卡， 0x01-有卡在；当返回结果为0时， 下面的SNR_LEN、SNR、SAK字段不存在；0x02-报文CRC校验错误；0x03-报文数据MAC校验错误；
	Snr          uint32 `json:"snr"`           // SNR	Hex	4	卡物理号
	Asn          string `json:"asn"`           // ASN	Hex	10	应用编号
	Sak          byte   `json:"sak"`           // SAK	Hex	1
	Ret          byte   `json:"ret"`           // 1字节 保留
	Mac          uint32 `json:"mac"`           // READER_NUMBER 到 RET 这几个字段进行	3DES 或国密计算，产生 MAC
}

func Bytes2FindCardRes(in []byte, flag byte, decryptFunc pls.DecrytFunc) (out *FindCardRes, err error) {
	if len(in) == 0 {
		err = fmt.Errorf("return data is nil")
		return
	}
	if in[0] != 0x91 {
		err = fmt.Errorf("return subcmd invalid, %v", in[0])
		return
	}
	out = &FindCardRes{}
	out.ReaderNumber = hex.EncodeToString(in[1:7])
	out.Rcode = in[7]
	if out.Rcode != 1 {
		return
	}

	out.Mac = binary.BigEndian.Uint32(in[24:28])
	// b, err := pls.FindCard_CheckMac(in[1:24], out.Mac, flag)
	// if err != nil {
	// 	return
	// }
	// if !b {
	// 	err = fmt.Errorf("mac invalid")
	// 	return
	// }
	bytplain, err := pls.FindCard_Decrypt(in[8:24], in[24:28], flag, decryptFunc)
	if err != nil {
		return
	}
	in = in[:8]
	in = append(in, bytplain...)

	out.Snr = binary.BigEndian.Uint32(in[8:12])
	out.Asn = strings.ToUpper(hex.EncodeToString(in[12:22]))
	out.Sak = in[22]
	out.Ret = in[23]
	return
}

type GetUserCheckInfoReq struct {
	ReaderNumber string `json:"reader_number"` // READER_NUMBER	Hex	6	读卡器编号，使用psam卡ID做读卡器编号
	Snr          uint32 `json:"snr"`           // SNR	Hex	4	卡物理号
	OptTime      string `json:"opt_time"`      // OP_TIME	BCD	7	操作时间，YYYYMMDDHHmmSS，年月日时分秒
	Ret          string `json:"ret"`           // 5字节 保留
	Mac          uint32 `json:"mac"`           // READER_NUMBER 到 RET 这几个字段进行	3DES 或国密计算，产生 MAC
}

func (s GetUserCheckInfoReq) ToBytes(flag byte) (out []byte) {
	bytTermNo, _ := hex.DecodeString(s.ReaderNumber)
	bytOpdt, _ := hex.DecodeString(s.OptTime)
	bytRet, _ := hex.DecodeString("0000000000")

	out = make([]byte, 0)
	out = append(out, 0x12)

	bytData := append(make([]byte, 0), bytTermNo...)
	bytData = binary.BigEndian.AppendUint32(bytData, s.Snr)
	bytData = append(bytData, bytOpdt...)
	bytData = append(bytData, bytRet...)

	out = append(out, bytData...)
	s.Mac, _ = pls.GenMac(bytData, flag)

	out = binary.BigEndian.AppendUint32(out, s.Mac)
	return
}

type GetUserCheckInfoRes struct {
	ReaderNumber string `json:"reader_number"` // READER_NUMBER	Hex	6	读卡器编号，使用psam卡ID做读卡器编号
	Rcode        uint16 `json:"rcode"`         // RCODE	Hex	2	结果： 0x9000-成功获取数据， 其他值-错误，未获取数据，下面的字段就不存在；0x0002-报文CRC校验错误；0x0003-报文数据MAC校验错误；
	Name         string `json:"name"`          // NAME	Hex	50	姓名；
	UserNumber   string `json:"user_number"`   // USER_NUMBER	Hex	21	身份号码，例如学工号
	Asn          string `json:"asn"`           // ASN	Hex	10	应用编号
	Cardno       uint32 `json:"cardno"`        // CARDNO	Hex	4	卡号， 如果没有卡号， 填0
	Ssn          string `json:"ssn"`           // 安全序列号 8字节
	OptTime      string `json:"opt_time"`      // OP_TIME	BCD	7	操作时间，YYYYMMDDHHmmSS，年月日时分秒
	Ret          string `json:"ret"`           // 12字节 保留
	Mac          uint32 `json:"mac"`           // READER_NUMBER 到 RET 这几个字段进行	3DES 或国密计算，产生 MAC
}

func Bytes2GetUserCheckInfoRes(in []byte, flag byte, decryptFunc pls.UserInfoDecrytFunc) (out *GetUserCheckInfoRes, res *model.GetIdentityInfoRes, err error) {
	if len(in) == 0 {
		err = fmt.Errorf("return data is nil")
		return
	}
	if in[0] != 0x92 {
		err = fmt.Errorf("return subcmd invalid, %v", in[0])
		return
	}
	out = &GetUserCheckInfoRes{}
	out.ReaderNumber = hex.EncodeToString(in[1:7])
	out.Rcode = binary.BigEndian.Uint16(in[7:9])
	if out.Rcode != 0x9000 {
		return
	}
	// out.Mac = binary.BigEndian.Uint32(in[121:125])
	// b, err := pls.CheckMac(in[1:121], out.Mac, flag)
	// if err != nil {
	// 	return
	// }
	// if !b {
	// 	err = fmt.Errorf("mac invalid")
	// 	return
	// }
	bytplain, res, err := pls.UserInfo_Decrypt(in[9:121], in[121:125], flag, decryptFunc)
	// bytplain, err := pls.Decrypt(in[9:121], flag)
	if err != nil {
		return
	}
	if bytplain != nil {
		in = in[:9]
		in = append(in, bytplain...)

		out.Name = utils.GbkBytes2Str(in[9:59])
		out.UserNumber = utils.GbkBytes2Str(in[59:80])
		out.Asn = strings.ToUpper(hex.EncodeToString(in[80:90]))
		out.Cardno = binary.BigEndian.Uint32(in[90:94])
		out.Ssn = strings.ToUpper(hex.EncodeToString(in[94:102]))
		out.OptTime = hex.EncodeToString(in[102:109])
		out.Ret = strings.ToUpper(hex.EncodeToString(in[109:121]))
	}

	return
}

type GetPayCheckInfoReq struct {
	ReaderNumber string `json:"reader_number"` // READER_NUMBER	Hex	6	读卡器编号，使用psam卡ID做读卡器编号
	Snr          uint32 `json:"snr"`           // SNR	Hex	4	卡物理号
	Tradeid      string `json:"tradeid"`       // TRADEID	Hex	32	交易流水号，随机数，要保证唯一
	OptAmount    uint32 `json:"opt_amount"`    // OP_AMOUNT	HEX	4	交易金额，单位：分
	OptTime      string `json:"opt_time"`      // OP_TIME	BCD	7	交易时间，YYYYMMDDHHmmSS，年月日时分秒
	Ret          byte   `json:"ret"`           // 1字节 保留
	Mac          uint32 `json:"mac"`           // READER_NUMBER 到 RET 这几个字段进行	3DES 或国密计算，产生 MAC
}

func (s GetPayCheckInfoReq) ToBytes(flag byte) (out []byte) {
	bytTermNo, _ := hex.DecodeString(s.ReaderNumber)
	bytOpdt, _ := hex.DecodeString(s.OptTime)
	bytTradeid, _ := hex.DecodeString(s.Tradeid)

	out = make([]byte, 0)
	out = append(out, 0x13)

	bytData := make([]byte, 0)
	bytData = append(bytData, bytTermNo...)
	bytData = binary.BigEndian.AppendUint32(bytData, s.Snr)
	bytData = append(bytData, bytTradeid...)
	bytData = binary.BigEndian.AppendUint32(bytData, s.OptAmount)
	bytData = append(bytData, bytOpdt...)
	bytData = append(bytData, s.Ret)

	out = append(out, bytData...)

	s.Mac, _ = pls.GenMac(bytData, flag)

	out = binary.BigEndian.AppendUint32(out, s.Mac)
	return
}

type GetPayCheckInfoRes struct {
	ReaderNumber string `json:"reader_number"` // READER_NUMBER	Hex	6	读卡器编号，使用psam卡ID做读卡器编号
	Rcode        uint16 `json:"rcode"`         // RCODE	Hex	2	结果： 0x9000-成功获取数据， 其他值-错误，未获取数据， 下面的字段就不存在；0x0002-报文CRC校验错误；0x0003-报文数据MAC校验错误
	Snr          uint32 `json:"snr"`           // SNR	Hex	4	卡物理号
	Asn          string `json:"asn"`           // ASN	Hex	10	应用编号
	Cardno       uint32 `json:"cardno"`        // CARDNO	Hex	4	卡号， 如果没有卡号， 填0
	Tradeid      string `json:"tradeid"`       // TRADEID	Hex	4	交易流水号，随机数，要保证唯一
	OptAmount    uint32 `json:"opt_amount"`    // OP_AMOUNT	HEX	4	交易金额，单位：分
	Ssn          string `json:"ssn"`           // 安全序列号 8字节
	OptTime      string `json:"opt_time"`      // OP_TIME	BCD	7	操作时间，YYYYMMDDHHmmSS，年月日时分秒
	Ret          string `json:"ret"`           // 12字节 保留
	Mac          uint32 `json:"mac"`           // READER_NUMBER 到 RET 这几个字段进行	3DES 或国密计算，产生 MAC
}

func Bytes2GetPayCheckInfoRes(in []byte, flag byte, decryptFunc pls.PayInfoDecrytFunc) (out *GetPayCheckInfoRes, res *model.GetTransactionInfoRes, err error) {
	if len(in) == 0 {
		err = fmt.Errorf("return data is nil")
		return
	}
	if in[0] != 0x93 {
		err = fmt.Errorf("return subcmd invalid, %v", in[0])
		return
	}
	out = &GetPayCheckInfoRes{}
	out.ReaderNumber = hex.EncodeToString(in[1:7])
	out.Rcode = binary.BigEndian.Uint16(in[7:9])
	if out.Rcode != 0x9000 {
		return
	}

	out.Mac = binary.BigEndian.Uint32(in[89:93])

	// b, err := pls.CheckMac(in[1:89], out.Mac, flag)
	// if err != nil {
	// 	return
	// }
	// if !b {
	// 	err = fmt.Errorf("mac invalid")
	// 	return
	// }

	// bytplain, err := pls.Decrypt(in[9:89], flag)
	bytplain, res, err := pls.PayInfo_Decrypt(in[9:89], in[89:93], flag, decryptFunc)
	if err != nil {
		return
	}
	if bytplain != nil {
		in = in[:9]
		in = append(in, bytplain...)

		out.Snr = binary.BigEndian.Uint32(in[9:13])
		out.Asn = strings.ToUpper(hex.EncodeToString(in[13:23]))
		out.Cardno = binary.BigEndian.Uint32(in[23:27])
		out.Ssn = strings.ToUpper(hex.EncodeToString(in[27:35]))
		out.Tradeid = strings.ToUpper(hex.EncodeToString(in[35:67]))
		out.OptAmount = binary.BigEndian.Uint32(in[67:71])
		out.OptTime = strings.ToUpper(hex.EncodeToString(in[71:78]))
		out.Ret = strings.ToUpper(hex.EncodeToString(in[78:89]))
	}

	return
}

type GetRemainReq struct {
	ReaderNumber string `json:"reader_number"` // READER_NUMBER	Hex	6	读卡器编号，使用psam卡ID做读卡器编号
	OffsetLen    uint16 `json:"offset_len"`    //已经接收到的被拆包的报文数据域的数据长度
}

func (s GetRemainReq) ToBytes() (out []byte) {
	bytTermNo, _ := hex.DecodeString(s.ReaderNumber)
	out = make([]byte, 0)
	out = append(out, 0x02)
	out = append(out, bytTermNo...)
	out = binary.BigEndian.AppendUint16(out, s.OffsetLen)
	return
}

type GetRemainRes struct {
	Data []byte `json:"data"`
}

func Bytes2GetRemainRes(in []byte) (out *GetRemainRes, err error) {
	if len(in) == 0 {
		err = fmt.Errorf("return data is nil")
		return
	}
	if in[0] != 0x91 {
		err = fmt.Errorf("return subcmd invalid, %v", in[0])
		return
	}
	out = &GetRemainRes{}
	out.Data = in
	return
}
