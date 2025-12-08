package pls

import "cardreaderdemo/utils"

func (s *pls) Param_Decrypt(in []byte) (out []byte, err error) {
	out, err = utils.Param_Decrypt(in)
	return
}

func (s *pls) Param_GenMac(in []byte, flag byte) (out uint32, err error) {
	out, err = utils.Param_GenMac(in)
	return
}

func (s *pls) Param_CheckMac(in []byte, mac uint32, flag byte) (b bool, err error) {
	if flag&0b00010000 == 0 {
		b = true
		return
	}
	outmac, err := utils.Param_GenMac(in)
	if err != nil {
		return
	}
	if mac != outmac {
		b = false
		return
	}
	b = true
	return
}
