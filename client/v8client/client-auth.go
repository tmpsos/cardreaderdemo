package v8client

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/gogf/gf/os/gcache"
)

func (s *ClientImpl) getToken(clientid, secretid string) (token string, err error) {
	url := "/auth/api/token"
	body := ""

	type stbody struct {
		Clientid string `json:"clientid"`
		Secretid string `json:"secretid"`
	}

	bytBody, _ := json.Marshal(stbody{
		Clientid: clientid,
		Secretid: secretid,
	})
	body = string(bytBody)

	url = fmt.Sprintf("%s%s", s.client.ServerUrl, url)

	out, err := s.client.HttpPostLogin(url, body)
	if err != nil {
		return
	}

	type stresp struct {
		Success    bool   `json:"success"`
		Message    string `json:"message"`
		ResultData struct {
			Token string `json:"token"`
		} `json:"resultData"`
	}

	resp := stresp{}
	err = json.Unmarshal([]byte(out), &resp)
	if err != nil {
		return
	}

	token = resp.ResultData.Token
	return
}

func (s *ClientImpl) checkToken() (token string, err error) {
	v, _ := gcache.Get("token")
	if v == nil {
		token, err = s.getToken(s.clientid, s.secretid)
		if err != nil {
			return
		}
		gcache.Set("token", token, time.Minute*10)
	}
	token = v.(string)
	return
}

func (s *ClientImpl) Login(clientid, secretid string) (err error) {
	s.clientid = clientid
	s.secretid = secretid

	token, err := s.getToken(s.clientid, s.secretid)
	if err != nil {
		return
	}
	gcache.Set("token", token, time.Minute*10)
	return
}
