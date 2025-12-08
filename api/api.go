package api

import (
	"cardreaderdemo/cardfunc"
	"cardreaderdemo/cardfunc/proto"
	"cardreaderdemo/client/v8client/model"
)

type CardfuncApi interface {
	SetClient(serverUrl string, clientid, secretid, cryptkey string, merchantno, poscode string, timeout int) (err error) // 设置客户端, 超时时间单位:毫秒
	Open(req *proto.OpenReq) (readerNumber string, err error)
	Close() (err error)
	Connect(slot int) (ats string, err error)
	DisConnect(slot int) (err error)

	GetUid() (uid string, err error)
	SendApdu(slot int, cmd string) (out string, err error)
	SendCtrlCmd(slot int, cmd string) (out string, err error)

	// ----------- 清华定制 -----------------
	GetPcdVer() (ver string, err error)
	SetParam(req *proto.SetParamReq) (err error)                                                                                 // 设置参数
	FindCard(req *proto.FindCardReq) (res *proto.FindCardRes, err error)                                                         // 寻卡
	GetUserCheckInfo(req *proto.GetUserCheckInfoReq) (res *proto.GetUserCheckInfoRes, sres *model.GetIdentityInfoRes, err error) // 取身份验证信息
	GetPayCheckInfo(req *proto.GetPayCheckInfoReq) (res *proto.GetPayCheckInfoRes, sres *model.GetTransactionInfoRes, err error) // 取交易验证信息

	SetParamByPlat() (err error) // 从平台申请读卡器参数并设置读卡器
}

func New() (ptr CardfuncApi) {
	return &cardfunc.CardFunc{}
}
