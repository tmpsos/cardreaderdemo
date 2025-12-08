package pls

import (
	"cardreaderdemo/utils"
)

func (s *pls) FindCard_GenMac(in []byte) (out uint32, err error) {
	if len(in)%16 != 0 {
		mod := len(in) % 16
		in = append(in, make([]byte, 16-mod)...)
	}
	out, err = utils.FindCard_GenMac(in)
	return
}

func (s *pls) FindCard_CheckMac(in []byte, mac uint32, flag byte) (b bool, err error) {
	if flag&0b00010000 == 0 {
		b = true
		return
	}
	outmac, err := utils.FindCard_GenMac(in)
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
