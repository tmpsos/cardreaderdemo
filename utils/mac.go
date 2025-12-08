package utils

import (
	"cardreaderdemo/algorithm"
	"encoding/binary"
	"encoding/hex"
)

func GenMac(in []byte) (out uint32, err error) {
	key := "E1ABDAA057CE02F3CBD60698148BF6A3"
	iv := "0000000000000000"
	bytin := in
	data := ""
	if len(in)%16 != 0 {
		mod := (16 - len(in)%16)
		bytpad := make([]byte, mod)
		bytin = append(bytin, bytpad...)
	}
	data = hex.EncodeToString(bytin)

	sout, err := algorithm.CalcPBOCMacDES_S(key, iv, data, 4)
	if err != nil {
		return
	}
	bytout, err := hex.DecodeString(sout)
	if err != nil {
		return
	}
	out = binary.BigEndian.Uint32(bytout)
	return
}

func Decrypt(bytin []byte) (bytou []byte, err error) {
	splain := ""
	cipher := hex.EncodeToString(bytin)
	splain, err = algorithm.TripleDes_S("AA88B30A54D069753C7ABE5D984E087D", cipher, 0)
	if err != nil {
		return
	}
	bytPlain, err := hex.DecodeString(splain)
	if err != nil {
		return
	}
	bytou = bytPlain
	return
}

func Encrypt(bytin []byte) (bytou []byte, err error) {
	splain := ""
	cipher := hex.EncodeToString(bytin)
	splain, err = algorithm.TripleDes_S("AA88B30A54D069753C7ABE5D984E087D", cipher, 1)
	if err != nil {
		return
	}
	bytPlain, err := hex.DecodeString(splain)
	if err != nil {
		return
	}
	bytou = bytPlain
	return
}

func Param_Decrypt(bytin []byte) (bytou []byte, err error) {
	splain := ""
	cipher := hex.EncodeToString(bytin)
	splain, err = algorithm.TripleDes_S("6AC2F54A513014BBCBA10665F4666FD4", cipher, 0)
	if err != nil {
		return
	}
	bytPlain, err := hex.DecodeString(splain)
	if err != nil {
		return
	}
	bytou = bytPlain
	return
}

func Param_GenMac(in []byte) (out uint32, err error) {
	key := "5414175C2AD0ABCB65591E197F4AD58D"
	iv := "0000000000000000"
	bytin := in
	data := ""

	bytin = append(bytin, 0x80)
	if len(bytin)%8 != 0 {
		mod := len(bytin) % 8
		bytin = append(bytin, make([]byte, 8-mod)...)
	}
	data = hex.EncodeToString(bytin)

	sout, err := algorithm.CalcPBOCMacDES_S(key, iv, data, 4)
	if err != nil {
		return
	}
	bytout, err := hex.DecodeString(sout)
	if err != nil {
		return
	}
	out = binary.BigEndian.Uint32(bytout)
	return
}

func FindCard_GenMac(in []byte) (out uint32, err error) {
	key := "2214100A35969B9E485152CCDF6B72F5"
	iv := "0000000000000000"
	bytin := in
	data := ""
	if len(in)%16 != 0 {
		mod := (16 - len(in)%16)
		bytpad := make([]byte, mod)
		bytin = append(bytin, bytpad...)
	}
	data = hex.EncodeToString(bytin)

	sout, err := algorithm.CalcPBOCMacDES_S(key, iv, data, 4)
	if err != nil {
		return
	}
	bytout, err := hex.DecodeString(sout)
	if err != nil {
		return
	}
	out = binary.BigEndian.Uint32(bytout)
	return
}

func FindCard_Decrypt(bytin []byte) (bytou []byte, err error) {
	splain := ""
	cipher := hex.EncodeToString(bytin)
	splain, err = algorithm.TripleDes_S("17DA06FE23250FD366EAD8050ED33275", cipher, 0)
	if err != nil {
		return
	}
	bytPlain, err := hex.DecodeString(splain)
	if err != nil {
		return
	}
	bytou = bytPlain
	return
}
