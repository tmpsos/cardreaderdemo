package pls

import (
	"cardreaderdemo/utils"
)

func (s *pls) Decrypt(in []byte, flag byte) (out []byte, err error) {
	if flag&0b00100000 == 0 {
		out = in
		return
	}
	out, err = utils.Decrypt(in)
	return
}

func (s *pls) GenMac(in []byte, flag byte) (out uint32, err error) {
	if flag&0b01000000 == 0 {
		return
	}
	if len(in)%16 != 0 {
		mod := len(in) % 16
		in = append(in, make([]byte, 16-mod)...)
	}
	out, err = utils.GenMac(in)
	return
}

func (s *pls) CheckMac(in []byte, mac uint32, flag byte) (b bool, err error) {
	if flag&0b00010000 == 0 {
		b = true
		return
	}
	outmac, err := utils.GenMac(in)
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
