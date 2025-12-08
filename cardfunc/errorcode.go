package cardfunc

var (
	error_map map[int]string
)

func init() {
	error_map = make(map[int]string)

	/* return 返回上层应用的返回值 */
	error_map[0x90000] = "成功获取配置数据"

	/* rcode 协议中的错误码 */
	error_map[0] = "卡不存在"
	error_map[1] = "卡存在"
	error_map[2] = "CRC校验错误"
	error_map[3] = "MAC校验错误"
	error_map[4] = "包长超限"
	error_map[5] = "命令不支持"
	error_map[6] = "MAC计算失败"
	error_map[7] = "读卡器编号不一致"
	error_map[8] = "读卡器编号全1"
	error_map[9] = "读卡器编号全0"
	error_map[10] = "卡物理号不一致"

	/* -> read card err */
	error_map[11] = "读卡公共信息区失败"
	error_map[12] = "获取名字失败"
	error_map[13] = "获取基本信息文件数据失败"
	error_map[14] = "获取敏感身份信息失败"
}

// /* ---> 错误返回值 (2Byte) */
// typedef enum {
//     /* rcode 协议中的错误码 */
//     TSINGHUA_RCODE_CARD_NOT_EXIST,          /* 卡不存在 */
//     TSINGHUA_RCODE_CARD_EXIST,              /* 卡存在 */
//     TSINGHUA_RCODE_CRC_CHECK_ERR,           /* CRC校验错误 */
//     TSINGHUA_RCODE_MAC_CHECK_ERR,           /* MAC校验错误 */
//     TSINGHUA_RCODE_PACK_TOO_LONG,           /* 包长超限 */
//     TSINGHUA_RCODE_SUB_CMD_ERR,             /* 命令不支持 */
//     TSINGHUA_RCODE_MAC_CALCULATION_FAILED,  /* MAC计算失败 */
//     TSINGHUA_RCODE_READER_NUM_INCONSISTENT, /* 读卡器编号不一致 */
//     TSINGHUA_RCODE_READER_NUM_ALL_1,        /* 读卡器编号全1 */
//     TSINGHUA_RCODE_READER_NUM_ALL_0,        /* 读卡器编号全0 */
//     TSINGHUA_RCODE_SNR_INCONSISTENT,        /* 卡物理号不一致 */
//     /* -> read card err */
//     TSINGHUA_RCODE_READ_PUBLIC_ERR,    /* 读卡公共信息区失败 */
//     TSINGHUA_RCODE_READ_NAME_ERR,      /* 获取名字失败 */
//     TSINGHUA_RCODE_READ_BASE_ERR,      /* 获取基本信息文件数据失败 */
//     TSINGHUA_RCODE_READ_SENSITIVE_ERR, /* 获取敏感身份信息失败 */
//     /* return 返回上层应用的返回值 */
//     TSINGHUA_RCODE_OK = 0x9000, /* 成功 */
// } _Tsinghua_Rcode;
