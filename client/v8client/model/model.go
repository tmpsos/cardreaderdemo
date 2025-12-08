package model

type GetDataReaderParamReq struct {
	Psamno       string `json:"psamno"`       // 读卡器PSAM卡号
	Opertime     string `json:"opertime"`     // 操作时间 yyyyMMddHHmmSS
	Reserveddata string `json:"reserveddata"` // 预留数据
}
type GetDataReaderParamRes struct {
	Psamno         string `json:"psamno"`         // 读卡器PSAM卡号
	Mac            string `json:"mac"`            // MAC值
	Encryptedvalue string `json:"encryptedvalue"` // 加密值
	Opertime       string `json:"opertime"`       // 操作时间
	Poscode        string `json:"poscode"`        // 设备号
	Merchantno     string `json:"merchantno"`     // 商户号
}

type GetIdentityInfoReq struct {
	Typexk         string `json:"typexk"`         // 寻卡标记 true false
	Merchantno     string `json:"merchantno"`     // 商户号
	Psamno         string `json:"psamno"`         // 读卡器PSAM卡号
	Poscode        string `json:"poscode"`        // 设备号
	Cardid         string `json:"cardid"`         // 卡物理号
	Cardasn        string `json:"cardasn"`        // 卡ASN
	Mac            string `json:"mac"`            // MAC值
	Encryptedvalue string `json:"encryptedvalue"` // 读卡器响应返回数据域
}

type GetIdentityInfoRes struct {
	Operdata  string `json:"operdata"`  // 操作结果
	Opertime  string `json:"opertime"`  // 操作时间
	Idserial  string `json:"idserial"`  // 学工号
	Username  string `json:"username"`  // 姓名
	Cardid    string `json:"cardid"`    // 卡物理号
	Cardno    int    `json:"cardno"`    // 卡号
	Cardsysno string `json:"cardsysno"` // 安全序列号
}

type GetTransactionInfoReq struct {
	Psamno         string `json:"psamno"`         // 读卡器PSAM卡号
	Poscode        string `json:"poscode"`        // 设备号
	Merchantno     string `json:"merchantno"`     // 商户号
	Cardid         string `json:"cardid"`         // 卡物理号
	Cardasn        string `json:"cardasn"`        // 卡ASN
	Mac            string `json:"mac"`            // MAC值
	Encryptedvalue string `json:"encryptedvalue"` // 读卡器响应返回数据域
}

type GetTransactionInfoRes struct {
	Operdata       string `json:"operdata"`       // 操作结果
	Txdate         string `json:"txdate"`         // 交易时间 yyyyMMddHHmmSS
	Businessjourno string `json:"businessjourno"` // 流水号
	Txamt          string `json:"txamt"`          // 交易金额 单位: 分
	Idserial       string `json:"idserial"`       // 学工号
	Username       string `json:"username"`       // 姓名
	Cardno         int    `json:"cardno"`         // 卡号
	Cardsysno      string `json:"cardsysno"`      // 安全序列号
	Balance        string `json:"balance"`        // 余额 单位: 分
	Journro        int    `json:"journro"`        //交易成功流水号
}

type Resp struct {
	Success    bool        `json:"success"`
	Message    string      `json:"message"`
	ResultData interface{} `json:"resultData"`
}
