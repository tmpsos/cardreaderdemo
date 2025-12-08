package cardfunc

import (
	"cardreaderdemo/cardfunc/pls"
	"cardreaderdemo/cardfunc/proto"
	"cardreaderdemo/client/v8client"
	"cardreaderdemo/client/v8client/model"
	"cardreaderdemo/mlog"
	"fmt"
	"strings"
	"time"
)

var CardFuncImpl CardFunc

type CardFunc struct {
	C            v8client.ClientApi
	readerNumber string
	merchantno   string // 商户号
	poscode      string // 设备号
	cardSnr      uint32 // 卡物理号 4字节
	cardAsn      string // 卡ASN 8字节
}

// 设置客户端, 超时时间单位:毫秒
func (s *CardFunc) SetClient(serverUrl string, clientid, secretid, cryptkey string, merchantno, poscode string, timeout int) (err error) {
	url := serverUrl

	c := v8client.NewClientImpl(url)

	err = c.Login(clientid, secretid)
	if err != nil {
		err = fmt.Errorf("login err, %v", err)
		return
	}
	c.SetEncryptKey(cryptkey)
	s.C = c
	pls.SetClient(c)

	s.merchantno = merchantno
	s.poscode = poscode
	return
}

func (s *CardFunc) Open(req *proto.OpenReq) (readerNumber string, err error) {
	res, err := sCardReader.Open(req)
	if err != nil {
		return
	}
	if res != nil {
		readerNumber = res.ReaderNumber
		s.readerNumber = res.ReaderNumber
	}

	return
}

func (s *CardFunc) Close() (err error) {
	err = sCardReader.Close()
	return
}

func (s *CardFunc) Connect(slot int) (ats string, err error) {
	ats, err = sCardReader.Connect(slot)
	return
}

func (s *CardFunc) DisConnect(slot int) (err error) {
	err = sCardReader.DisConnect(slot)
	return
}

func (s *CardFunc) SendApdu(slot int, cmd string) (out string, err error) {
	cmd = strings.ReplaceAll(cmd, " ", "")
	cmd = strings.ToUpper(cmd)

	mlog.Logger.Infof("(slot-%v) # %s", slot, cmd)
	out, err = sCardReader.SendApdu(slot, cmd)
	if err != nil {
		return
	}

	ss := strings.ToUpper(out)
	mlog.Logger.Infof("(slot-%v) > %s", slot, ss)
	return
}

func (s *CardFunc) GetUid() (uid string, err error) {
	cmd := ""
	cmd = strings.ReplaceAll(cmd, " ", "")
	cmd = strings.ToUpper(cmd)
	slot := 1
	out, err := sCardReader.SendApdu(slot, cmd)
	if err != nil {
		return
	}

	ss := strings.ToUpper(out)
	uid = ss
	return
}

func (s *CardFunc) SendCtrlCmd(slot int, cmd string) (out string, err error) {
	cmd = strings.ReplaceAll(cmd, " ", "")
	cmd = strings.ToUpper(cmd)

	mlog.Logger.Infof("(slot-%v) # %s", slot, cmd)
	out, err = sCardReader.SendCtrlCmd(slot, cmd)
	if err != nil {
		return
	}

	ss := strings.ToUpper(out)
	mlog.Logger.Infof("(slot-%v) > %s", slot, ss)
	return ss, nil
}

// 设置参数
func (s *CardFunc) SetParam(req *proto.SetParamReq) (err error) {
	res, err := sCardReader.SetParam(req)
	if err != nil {
		return
	}
	if res.Rcode != 0x9000 {
		err = fmt.Errorf("retcode=%d, %s", res.Rcode, error_map[int(res.Rcode)])
		return
	}
	return
}

// 从平台申请读卡器参数并设置读卡器
func (s *CardFunc) SetParamByPlat() (err error) {
	c := s.C
	readerParamRes, err := c.GetDataReaderParam(&model.GetDataReaderParamReq{
		Opertime: time.Now().Format("20060102150405"),
		Psamno:   s.readerNumber,
	})
	if err != nil {
		fmt.Printf("登录失败, %v\n", err)
		return
	}
	fmt.Printf("读卡器参数, %+v\n", readerParamRes)
	if len(readerParamRes.Encryptedvalue) != 64 {
		err = fmt.Errorf("读卡器参数密文值，长度不对")
		return
	}

	paramCipher := readerParamRes.Encryptedvalue
	mac := readerParamRes.Mac

	res, err := sCardReader.SetParamStr(paramCipher, mac)
	if err != nil {
		return
	}
	if res.Rcode != 0x9000 {
		err = fmt.Errorf("retcode=%d, %s", res.Rcode, error_map[int(res.Rcode)])
		return
	}
	return
}

// 寻卡
func (s *CardFunc) FindCard(req *proto.FindCardReq) (res *proto.FindCardRes, err error) {
	// res, err = sCardReader.FindCard(req, utils.FindCard_Decrypt)
	res, err = sCardReader.FindCard(req, s.FindCard_Decrypt)
	if err != nil {
		return
	}
	if res.Rcode != 1 {
		err = fmt.Errorf("retcode=%d, %s", res.Rcode, error_map[int(res.Rcode)])
		return
	}
	s.cardSnr = res.Snr
	s.cardAsn = res.Asn
	return
}

func (s *CardFunc) GetUserCheckInfo(req *proto.GetUserCheckInfoReq) (res *proto.GetUserCheckInfoRes, sres *model.GetIdentityInfoRes, err error) {
	res, sres, err = sCardReader.GetUserCheckInfo(req, s.GetUserCheckInfo_Decrypt)
	if err != nil {
		return
	}
	return
}

func (s *CardFunc) GetPayCheckInfo(req *proto.GetPayCheckInfoReq) (res *proto.GetPayCheckInfoRes, sres *model.GetTransactionInfoRes, err error) {
	res, sres, err = sCardReader.GetPayCheckInfo(req, s.PayInfo_Decrypt)
	if err != nil {
		return
	}
	return
}

// 终端编号
func (s *CardFunc) GetTermNo() (termNo string, err error) {
	termNo, err = sCardReader.GetTermNo()
	termNo = strings.ToUpper(termNo)
	return
}

func (s *CardFunc) GetPcdVer() (ver string, err error) {
	res, err := sCardReader.SendCtrlCmd(0, "ff050000")
	if err != nil {
		return
	}
	sw := res[len(res)-4:]
	if sw != "9000" {
		err = fmt.Errorf("非9000, %v", sw)
		return
	}
	ver = res[:4]
	ver = strings.ToUpper(ver)
	return
}
