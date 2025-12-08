package cardfunc

import (
	"cardreaderdemo/client/v8client/model"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/gogf/gf/frame/g"
)

func (s *CardFunc) FindCard_Decrypt(bytin, bytmac []byte) (bytou []byte, err error) {
	c := s.C
	cipher := strings.ToUpper(hex.EncodeToString(bytin))
	mac := strings.ToUpper(hex.EncodeToString(bytmac))

	idInfoRes, err := c.GetIdentityInfo(&model.GetIdentityInfoReq{
		Typexk:         "true",
		Psamno:         s.readerNumber,
		Merchantno:     s.merchantno, // 商户号
		Poscode:        s.poscode,    // 设备号
		Cardid:         "00000000",   // 卡物理号
		Mac:            mac,          // MAC值
		Encryptedvalue: cipher,       // 读卡器响应返回数据域
	})
	if err != nil {
		g.Log().Warningf("解密寻卡信息异常, %v", err)
		return
	}
	g.Log().Infof("解密寻卡信息成功, %+v", idInfoRes)
	bytou, err = hex.DecodeString(idInfoRes.Operdata)
	if err != nil {
		return
	}
	return
}

func (s *CardFunc) GetUserCheckInfo_Decrypt(bytin, bytmac []byte) (bytou []byte, res *model.GetIdentityInfoRes, err error) {
	c := s.C
	cipher := strings.ToUpper(hex.EncodeToString(bytin))
	mac := strings.ToUpper(hex.EncodeToString(bytmac))

	idInfoRes, err := c.GetIdentityInfo(&model.GetIdentityInfoReq{
		Typexk:         "false",
		Psamno:         s.readerNumber,
		Merchantno:     s.merchantno,                 // 商户号
		Poscode:        s.poscode,                    // 设备号
		Cardid:         fmt.Sprintf("%d", s.cardSnr), // 卡物理号
		Cardasn:        s.cardAsn,
		Mac:            mac,    // MAC值
		Encryptedvalue: cipher, // 读卡器响应返回数据域
	})
	if err != nil {
		g.Log().Warningf("验证身份异常, %v", err)
		return
	}
	g.Log().Infof("验证身份成功, %+v", idInfoRes)
	res = idInfoRes
	return
}

func (s *CardFunc) PayInfo_Decrypt(bytin, bytmac []byte) (bytou []byte, res *model.GetTransactionInfoRes, err error) {
	c := s.C
	cipher := strings.ToUpper(hex.EncodeToString(bytin))
	mac := strings.ToUpper(hex.EncodeToString(bytmac))

	sres, err := c.GetTransactionInfo(&model.GetTransactionInfoReq{
		Psamno:         s.readerNumber,
		Merchantno:     s.merchantno,                 // 商户号
		Poscode:        s.poscode,                    // 设备号
		Cardid:         fmt.Sprintf("%d", s.cardSnr), // 卡物理号
		Cardasn:        s.cardAsn,
		Mac:            mac,    // MAC值
		Encryptedvalue: cipher, // 读卡器响应返回数据域
	})
	if err != nil {
		g.Log().Warningf("扣费异常, %v", err)
		return
	}
	g.Log().Infof("扣费成功, %+v", sres)
	res = sres
	return
}
