package v8client

import (
	"cardreaderdemo/algorithm"
	"cardreaderdemo/client/v8client/htlog"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/frame/g"
)

type Client struct {
	ServerUrl string // 服务地址
	key       string // 加密密钥
}

// 封装服务端接口，让代码可以像本地代码一样调用
func NewClent(serverUrl string) (out *Client) {
	out = &Client{
		ServerUrl: serverUrl,
	}
	return
}

func (s *Client) SetEncryptKey(k string) {
	s.key = k
}

func getTimeout() (timeout int) {
	timeout = g.Cfg().GetInt("debug.api-timeout", 3)
	return
}

func (s *Client) HttpPostBusi(url string, token string, data string) (out string, err error) {
	rawUrl := url

	timeout := time.Duration(getTimeout())

	kclient := g.Client()
	kclient.SetTimeout(time.Second * timeout)

	// 参数加密
	cipherBody, err := algorithm.V8_SM4CryptCbc(s.key, data)
	if err != nil {
		err = fmt.Errorf("请求报文加密失败, %v", err)
		return
	}
	// 签名
	sign := algorithm.SM3_Hash(cipherBody)

	kclient.SetHeader("sign", sign)
	kclient.SetHeader("Token", token)
	kclient.SetHeader("Content-Type", "application/json;charset=UTF-8")
	startTime := time.Now()
	r, err := kclient.Post(rawUrl, cipherBody)
	if err != nil {
		strErr := err.Error()
		if strings.Contains(strErr, "context deadline exceeded (Client.Timeout exceeded while awaiting headers") {
			err = fmt.Errorf("接口%s%v超时", s.ServerUrl, url)
			return
		} else if strings.Contains(strErr, "read: connection reset by peer") {
			err = fmt.Errorf("接口%s%v拒绝连接", s.ServerUrl, url)
			return
		} else if strings.Contains(strErr, "wsarecv: An existing connection was forcibly closed by the remote host.") {
			err = fmt.Errorf("接口%s%v拒绝连接", s.ServerUrl, url)
			return
		}
		return
	}

	timeDuration := time.Since(startTime)
	outByte := r.ReadAll()
	htlog.Logger(url, s.ServerUrl, timeDuration, url, string(data), string(outByte))
	out = string(outByte)

	if len(out) == 0 {
		err = fmt.Errorf("服务端返回信息为空")
		return
	}

	if len(out) < 2 {
		err = fmt.Errorf("服务端返回信息JSON格式不正确")
		return
	}

	if out[0] != '{' || out[len(out)-1] != '}' {
		err = fmt.Errorf("服务端返回信息JSON格式不正确")
		return
	}

	res := &CommonMessage{}
	err = json.Unmarshal([]byte(out), res)
	if err != nil {
		return
	}
	if !res.Success {
		sResultData, ok := res.ResultData.(string)
		if ok {
			outPlainResult, errDecrypt := algorithm.V8_SM4CryptCbc_Decrypt(s.key, sResultData)
			if errDecrypt != nil {
				err = fmt.Errorf("解密resultData失败, %v", errDecrypt)
				return
			}
			message, okError := errorList[res.Message]
			if !okError {
				message = res.Message
			} else {
				message = fmt.Sprintf("%s,%s", res.Message, message)
			}

			err = fmt.Errorf("status=%v, message=%v, resultdata=%v", res.Status, message, outPlainResult)
		} else {
			message, okError := errorList[res.Message]
			if !okError {
				message = res.Message
			}
			err = fmt.Errorf("status=%v, message=%v", res.Status, message)
		}
		return
	}
	sResultData, ok := res.ResultData.(string)
	if ok {
		outPlainResult, errDecrypt := algorithm.V8_SM4CryptCbc_Decrypt(s.key, sResultData)
		if errDecrypt != nil {
			err = fmt.Errorf("解密resultData失败, %v", errDecrypt)
			return
		}
		out = outPlainResult
	}

	return
}

type CommonMessage struct {
	ResultData interface{} `json:"resultData,omitempty"`
	Success    bool        `json:"success,omitempty"`
	Error      string      `json:"error,omitempty"`
	Status     int         `json:"status,omitempty"`
	Message    string      `json:"message,omitempty"`
	Path       string      `json:"path,omitempty"`
	Timestamp  string      `json:"timestamp,omitempty"`
}

func (s *Client) HttpPostLogin(url string, data string) (out string, err error) {
	rawUrl := url

	timeout := time.Duration(getTimeout())

	kclient := g.Client()
	kclient.SetTimeout(time.Second * timeout)

	kclient.SetHeader("Content-Type", "application/json")
	startTime := time.Now()
	r, err := kclient.Post(rawUrl, data)
	if err != nil {
		strErr := err.Error()
		if strings.Contains(strErr, "context deadline exceeded (Client.Timeout exceeded while awaiting headers") {
			err = fmt.Errorf("接口%s%v超时", s.ServerUrl, url)
			return
		} else if strings.Contains(strErr, "read: connection reset by peer") {
			err = fmt.Errorf("接口%s%v拒绝连接", s.ServerUrl, url)
			return
		} else if strings.Contains(strErr, "wsarecv: An existing connection was forcibly closed by the remote host.") {
			err = fmt.Errorf("接口%s%v拒绝连接", s.ServerUrl, url)
			return
		}
		return
	}

	timeDuration := time.Since(startTime)
	outByte := r.ReadAll()
	htlog.Logger(url, s.ServerUrl, timeDuration, url, string(data), string(outByte))
	out = string(outByte)

	if len(out) == 0 {
		err = fmt.Errorf("服务端返回信息为空")
		return
	}

	if len(out) < 2 {
		err = fmt.Errorf("服务端返回信息JSON格式不正确")
		return
	}

	if out[0] != '{' || out[len(out)-1] != '}' {
		err = fmt.Errorf("服务端返回信息JSON格式不正确")
		return
	}

	res := &CommonMessage{}
	err = json.Unmarshal([]byte(out), res)
	if err != nil {
		return
	}
	if !res.Success {
		err = fmt.Errorf("status=%v, message=%v", res.Status, res.Message)
		return
	}
	return
}
