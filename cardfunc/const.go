package cardfunc

// ------------- 常量 ----------------
const (
	PACKGE_MAX_LEN uint16 = 56 // 最大报文长度
)

// ------------- 标准指令 ----------------
const (
	H2CMD_STD_EXCHANGEDATA uint8 = 0x50
	H2CMD_STD_REGETDATA    uint8 = 0x51
	H2CMD_STD_STATUS       uint8 = 0x52
	H2CMD_STD_ICCPOWERON   uint8 = 0x62 // 连接
	H2CMD_STD_ICCPOWEROFF  uint8 = 0x63 // 断开
	H2CMD_STD_XFRBLOCK     uint8 = 0x6f // APDU指令
	H2CMD_STD_ESCAPE       uint8 = 0x6b // 控制指令
	H2CMD_STD_CUSTOM       uint8 = 0x71 // 定制指令
)

// ---------- 清华定制 ----------------
const (
	H2CMD_CTM_QH_GETPCDINFO     uint8 = 0x01 // 查询读卡器信息
	H2CMD_CTM_QH_GETREMAINPACK  uint8 = 0x02 // 查询并获取后续拆包报文
	H2CMD_CTM_QH_FINDCARD       uint8 = 0x11 // 寻卡
	H2CMD_CTM_QH_GETIDCHECKINFO uint8 = 0x12 // 获取身份验证信息
	H2CMD_CTM_QH_GETTXCHECKINFO uint8 = 0x13 // 获取交易验证信息
	H2CMD_CTM_QH_CUSTOMCMD      uint8 = 0x30 // 定制
)
