package v8client

import (
	"cardreaderdemo/client/v8client/model"
	"encoding/json"
	"fmt"

	"github.com/gogf/gf/frame/g"
)

type ClientApi interface {
	GetDataReaderParam(req *model.GetDataReaderParamReq) (res *model.GetDataReaderParamRes, err error) // 获取读卡器配置参数
	GetIdentityInfo(req *model.GetIdentityInfoReq) (res *model.GetIdentityInfoRes, err error)          // 获取身份验证信息
	GetTransactionInfo(req *model.GetTransactionInfoReq) (res *model.GetTransactionInfoRes, err error) // 获取交易数据信息
}

type ClientImpl struct {
	client *Client

	clientid string // 平台分配
	secretid string // 平台分配
}

func NewClientImpl(url string) *ClientImpl {
	c := NewClent(url)
	return &ClientImpl{
		client: c,
	}
}

func (s *ClientImpl) SetEncryptKey(k string) {
	s.client.SetEncryptKey(k)
	return
}

// 获取读卡器配置参数
func (s *ClientImpl) GetDataReaderParam(req *model.GetDataReaderParamReq) (res *model.GetDataReaderParamRes, err error) {
	token, err := s.checkToken()
	if err != nil {
		return
	}
	url := "/business/getDataReaderParam"
	body := ""
	bytBody, _ := json.Marshal(req)
	body = string(bytBody)

	url = fmt.Sprintf("%s%s", s.client.ServerUrl, url)

	out, err := s.client.HttpPostBusi(url, token, body)
	if err != nil {
		return
	}
	res = &model.GetDataReaderParamRes{}
	err = json.Unmarshal([]byte(out), res)
	if err != nil {
		return
	}
	return
}

// 获取身份验证信息
func (s *ClientImpl) GetIdentityInfo(req *model.GetIdentityInfoReq) (res *model.GetIdentityInfoRes, err error) {
	token, err := s.checkToken()
	if err != nil {
		return
	}
	url := "/business/getIdentityInfo"
	body := ""
	bytBody, _ := json.Marshal(req)
	body = string(bytBody)
	url = fmt.Sprintf("%s%s", s.client.ServerUrl, url)
	out, err := s.client.HttpPostBusi(url, token, body)
	if err != nil {
		return
	}
	res = &model.GetIdentityInfoRes{}
	err = json.Unmarshal([]byte(out), res)
	if err != nil {
		g.Log().Infof("json unmarshal err, %v", out)
		return
	}
	return
}

// 获取交易数据信息
func (s *ClientImpl) GetTransactionInfo(req *model.GetTransactionInfoReq) (res *model.GetTransactionInfoRes, err error) {
	token, err := s.checkToken()
	if err != nil {
		return
	}
	url := "/business/getTransactionInfo"
	body := ""
	bytBody, _ := json.Marshal(req)
	body = string(bytBody)

	url = fmt.Sprintf("%s%s", s.client.ServerUrl, url)
	out, err := s.client.HttpPostBusi(url, token, body)
	if err != nil {
		return
	}
	res = &model.GetTransactionInfoRes{}
	err = json.Unmarshal([]byte(out), res)
	if err != nil {
		g.Log().Infof("json unmarshal err, %v", out)
		return
	}
	return
}
