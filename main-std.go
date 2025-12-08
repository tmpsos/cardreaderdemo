package main

import (
	"cardreaderdemo/api"
	"cardreaderdemo/cardfunc/proto"
	"fmt"
)

func main_std() {
	cardreader := api.New()

	// 连接读卡器
	_, err := cardreader.Open(&proto.OpenReq{
		ProtoType: 0x01, // hid读卡器
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	// 断开读卡器
	defer cardreader.Close()

	version, err := cardreader.GetPcdVer()
	if err != nil {
		fmt.Println("取读卡器版本失败", err)
		return
	}
	fmt.Printf("读卡器版本: %s\n", version)

	ats, err := cardreader.Connect(1)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer cardreader.DisConnect(1)

	fmt.Printf("连接卡片, ats: %s\n", ats)

	res, err := cardreader.SendApdu(1, "00A4 0000 02 3F00")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Select MF, res: %s\n", res)
	_, err = cardreader.SendCtrlCmd(1, "FF 0201 0100")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("读卡器DEMO,end")
}
