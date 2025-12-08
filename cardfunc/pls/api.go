package pls

import (
	"cardreaderdemo/client/v8client/model"
	"cardreaderdemo/utils"
	"encoding/hex"
	"fmt"

	"github.com/gogf/gf/frame/g"
)

func Decrypt(in []byte, flag byte) (out []byte, err error) {
	if !_mock {
		if !_init {
			err = fmt.Errorf("客户端未初始化")
			return
		}
	}
	out, err = _pls.Decrypt(in, flag)
	return
}

func GenMac(in []byte, flag byte) (out uint32, err error) {
	if !_mock {
		if !_init {
			err = fmt.Errorf("客户端未初始化")
			return
		}
	}
	out, err = utils.GenMac(in)
	return
}

func CheckMac(in []byte, mac uint32, flag byte) (b bool, err error) {
	if !_mock {
		if !_init {
			err = fmt.Errorf("客户端未初始化")
			return
		}
	}
	b, err = _pls.CheckMac(in, mac, flag)
	return
}

func FindCard_GenMac(in []byte) (out uint32, err error) {
	if !_mock {
		if !_init {
			err = fmt.Errorf("客户端未初始化")
			return
		}
	}
	out, err = _pls.FindCard_GenMac(in)
	return
}

func FindCard_CheckMac(in []byte, mac uint32, flag byte) (b bool, err error) {
	if !_mock {
		if !_init {
			err = fmt.Errorf("客户端未初始化")
			return
		}
	}

	b, err = _pls.FindCard_CheckMac(in, mac, flag)
	return
}

func FindCard_Decrypt(in, mac []byte, flag byte, decryptFunc DecrytFunc) (out []byte, err error) {
	if !_mock {
		if !_init {
			err = fmt.Errorf("客户端未初始化")
			return
		}
	}

	if flag&0b00100000 == 0 {
		out = in
		return
	}

	out, err = decryptFunc(in, mac)
	return
}

func UserInfo_Decrypt(in, mac []byte, flag byte, decryptFunc UserInfoDecrytFunc) (out []byte, res *model.GetIdentityInfoRes, err error) {
	if !_mock {
		if !_init {
			err = fmt.Errorf("客户端未初始化")
			return
		}
	}

	if flag&0b00100000 == 0 {
		out = in
		return
	}

	out, res, err = decryptFunc(in, mac)
	return
}

func PayInfo_Decrypt(in, mac []byte, flag byte, decryptFunc PayInfoDecrytFunc) (out []byte, res *model.GetTransactionInfoRes, err error) {
	if !_mock {
		if !_init {
			err = fmt.Errorf("客户端未初始化")
			return
		}
	}

	if flag&0b00100000 == 0 {
		out = in
		return
	}

	out, res, err = decryptFunc(in, mac)
	return
}

func Param_Decrypt(in []byte) (out []byte, err error) {
	if !_mock {
		if !_init {
			err = fmt.Errorf("客户端未初始化")
			return
		}
	}

	out, err = _pls.Param_Decrypt(in)
	return
}

func Param_GenMac(in []byte, flag byte) (out uint32, err error) {
	if !_mock {
		if !_init {
			err = fmt.Errorf("客户端未初始化")
			return
		}
	}
	g.Log().Infof("mac数据域: %s", hex.EncodeToString(in))
	out, err = _pls.Param_GenMac(in, flag)
	return
}

func Param_CheckMac(in []byte, mac uint32, flag byte) (b bool, err error) {
	if !_mock {
		if !_init {
			err = fmt.Errorf("客户端未初始化")
			return
		}
	}
	b, err = _pls.Param_CheckMac(in, mac, flag)
	return
}
