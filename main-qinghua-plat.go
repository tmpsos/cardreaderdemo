package main

import (
	"cardreaderdemo/api"
	"cardreaderdemo/cardfunc/proto"
	"cardreaderdemo/utils"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/gogf/gf/frame/g"
)

var (
	param Param
)

type Param struct {
	ServerUrl  string `json:"server_url"`
	Clientid   string `json:"clientid"`
	Secretid   string `json:"secretid"`
	Cryptkey   string `json:"cryptkey"`
	Merchantno string `json:"merchantno"`
	Poscode    string `json:"poscode"`
	Timeout    int    `json:"timeout"`
}

func UpdateConfig() {
	param.ServerUrl = g.Cfg().GetString("params.serverUrl")
	param.Clientid = g.Cfg().GetString("params.clientid")
	param.Secretid = g.Cfg().GetString("params.secretid")
	param.Cryptkey = g.Cfg().GetString("params.cryptkey")
	param.Merchantno = g.Cfg().GetString("params.merchantno")
	param.Poscode = g.Cfg().GetString("params.poscode")
	param.Timeout = g.Cfg().GetInt("params.timeout")
	fmt.Printf("配置信息:\n%+v\n", param)
}

// 核身
func main_qinghua_plat_heshen() {
	UpdateConfig()

	cardreader := api.New()

	// 连接读卡器
	readerNumber, err := cardreader.Open(&proto.OpenReq{
		ProtoType: 0x01, // hid读卡器
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	// 断开读卡器
	defer cardreader.Close()
	fmt.Println("--> 读卡器编号:", readerNumber)

	version, err := cardreader.GetPcdVer()
	if err != nil {
		fmt.Println("取读卡器版本失败", err)
		return
	}
	fmt.Printf("--> 读卡器版本: %s\n", version)

	err = cardreader.SetClient(param.ServerUrl, param.Clientid, param.Secretid, param.Cryptkey,
		param.Merchantno, param.Poscode, param.Timeout)
	if err != nil {
		fmt.Println("配置客户端失败", err)
		return
	}

	err = cardreader.SetParamByPlat()
	if err != nil {
		fmt.Println("配置参数失败", err)
		return
	}

	// 寻卡
	findRes, err := cardreader.FindCard(&proto.FindCardReq{
		ReaderNumber: readerNumber, // 应该使用Copy
	})
	if err != nil {
		fmt.Println("寻卡失败", err)
		return
	}
	fmt.Printf("--> 寻卡, %+v\n", findRes)

	// 取身份验证信息
	_, sres, err := cardreader.GetUserCheckInfo(&proto.GetUserCheckInfoReq{
		ReaderNumber: readerNumber,
		Snr:          findRes.Snr,
		OptTime:      time.Now().Format("20060102150405"),
	})
	if err != nil {
		fmt.Printf("取身份验证信息失败, %v\n", err)
		return
	}
	fmt.Printf("--> 取身份验证信息, %+v\n", sres)
}

// 扣费
func main_qinghua_plat_change() {
	UpdateConfig()

	cardreader := api.New()

	// 连接读卡器
	readerNumber, err := cardreader.Open(&proto.OpenReq{
		ProtoType: 0x01, // hid读卡器
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	// 断开读卡器
	defer cardreader.Close()
	fmt.Println("--> 读卡器编号:", readerNumber)

	version, err := cardreader.GetPcdVer()
	if err != nil {
		fmt.Println("取读卡器版本失败", err)
		return
	}
	fmt.Printf("--> 读卡器版本: %s\n", version)

	err = cardreader.SetClient(param.ServerUrl, param.Clientid, param.Secretid, param.Cryptkey,
		param.Merchantno, param.Poscode, param.Timeout)
	if err != nil {
		fmt.Println("配置客户端失败", err)
		return
	}

	err = cardreader.SetParamByPlat()
	if err != nil {
		fmt.Println("配置参数失败", err)
		return
	}

	// 寻卡
	findRes, err := cardreader.FindCard(&proto.FindCardReq{
		ReaderNumber: readerNumber, // 应该使用Copy
	})
	if err != nil {
		fmt.Println("寻卡失败", err)
		return
	}
	fmt.Printf("--> 寻卡, %+v\n", findRes)

	// 取交易验证信息
	payParam := &proto.GetPayCheckInfoReq{
		ReaderNumber: readerNumber,
		Snr:          findRes.Snr,
		Tradeid:      hex.EncodeToString(utils.Str2GbkBytes("newcapecDemo" + time.Now().Format("20060102150405"))), // 交易流水号 32字节
		OptAmount:    1,                                                                                            // 交易金额
		OptTime:      time.Now().Format("20060102150405"),                                                          // "20060102150405",                                                   //    time.Now().Format("20060102150405"),
	}
	fmt.Println("--> 扣费参数:", payParam)
	_, chargeRes, err := cardreader.GetPayCheckInfo(payParam)
	if err != nil {
		fmt.Println("取交易验证信息失败", err)
		return
	}
	fmt.Printf("--> 交易验证信息, %+v\n", chargeRes)
	// 扣费结果提交
	fmt.Println("读卡器DEMO,end")
}
