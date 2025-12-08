package v8client

var errorList map[string]string

func init() {
	errorList = make(map[string]string, 0)

	errorList["CORE10005"] = "系统错误"
	errorList["CORE20517"] = "POS信息不存在"
	errorList["CORE80002"] = "商户号不存在"
	errorList["CORE20266"] = "卡户信息不存在"
	errorList["CORE20262"] = "基础账户信息不存在"

	errorList["2004"] = "需要密码认证"
	errorList["2005"] = "余额异常"
	errorList["2006"] = "身份不允许消费"
	errorList["2010"] = "密码错误"
	errorList["2020"] = "禁止消费"
	errorList["3001"] = "无效请求"
	errorList["4001"] = "无需发放产品"
	errorList["4002"] = "产品表达式不存在"
	errorList["9001"] = "请求失败"
	errorList["9002"] = "系统异常"
	errorList["9003"] = "参数校验失败"
	errorList["9008"] = "禁止请求"

}
