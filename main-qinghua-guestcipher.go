package main

import (
	"cardreaderdemo/api"
	"cardreaderdemo/cardfunc/proto"
	"fmt"
	"time"
)

func main_qinghua_guestcipher() {
	fmt.Println("读卡器DEMO,starting")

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
	fmt.Println("读卡器编号:", readerNumber)

	version, err := cardreader.GetPcdVer()
	if err != nil {
		fmt.Println("取读卡器版本失败", err)
		return
	}
	fmt.Printf("读卡器版本: %s\n", version)

	url := "http://192.168.11.11:8080"
	err = cardreader.SetClient(url, "", "", "", "", "", 300)
	if err != nil {
		fmt.Println("设置三方接入服务地址失败", err)
		return
	}
	fmt.Printf("三方接入服务地址: %s\n", url)

	param := &proto.SetParamReq{
		AlgFlag:          0,                  // 算法标识: 0-3des, 1-国密
		ReaderNumber:     readerNumber,       // 读卡器编号
		EncryptFlag:      0b00110000,         // 0x00-报文不加密, 0x01-报文关键数据加密
		EncryptKey:       0x2703,             // 报文加解密密钥索引
		VarfactorFlag:    0x00,               // 加解密分散因子使用方法: 0-使用下发的分散因子, 1-使用ASN分散;
		Varfactor:        "0102030405060708", // 加解密分散因子
		MacEncryptKey:    0x2801,             // 计算MAC密钥索引
		MacVarfactorFlag: 0x00,               // MAC分散因子使用方法: 0-使用下发的分散因子, 1-使用ASN分散;
		MacVarFactor:     "0102030405060708", // 计算MAC分散因子
		Time:             "20060102150405",   // 时间，YYYYMMDDHHmmSS，年月日时分秒
		Ret:              "0000",
	}
	fmt.Printf("配置参数: %+v\n控制位: 0b%08b\n", param, param.EncryptFlag)
	err = cardreader.SetParam(param)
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
	fmt.Printf("寻卡, %+v\n", findRes)

	// 取身份验证信息
	readRes, _, err := cardreader.GetUserCheckInfo(&proto.GetUserCheckInfoReq{
		ReaderNumber: readerNumber,
		Snr:          findRes.Snr,
		OptTime:      time.Now().Format("20060102150405"),
	})
	if err != nil {
		fmt.Println("取身份验证信息失败", err)
		return
	}
	fmt.Printf("身份验证信息, %+v\n", readRes)

	// 取交易验证信息
	chargeRes, _, err := cardreader.GetPayCheckInfo(&proto.GetPayCheckInfoReq{
		ReaderNumber: readerNumber,
		Snr:          findRes.Snr,
		Tradeid:      "1234567812345678123456781234567812345678123456781234567812345678", // 交易流水号
		OptAmount:    100,                                                                // 交易金额
		OptTime:      time.Now().Format("20060102150405"),                                // "20060102150405",                                                   //    time.Now().Format("20060102150405"),
	})
	if err != nil {
		fmt.Println("取交易验证信息失败", err)
		return
	}
	fmt.Printf("交易验证信息, %+v\n", chargeRes)
	// 扣费结果提交

	fmt.Println("读卡器DEMO,end")
}
