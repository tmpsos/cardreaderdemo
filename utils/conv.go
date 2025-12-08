package utils

import (
	"encoding/hex"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func HexStr2Bytes(in string) (ou []byte) {
	ou, _ = hex.DecodeString(in)
	return
}

func GbkHexStr2Str(in string) (out string) {
	bytIn, _ := hex.DecodeString(in)

	count := len(bytIn)
	index := 0
	for i := count - 1; i > 0; i-- {
		if bytIn[i] != 0 {
			index = i + 1
			break
		}
	}

	out, _ = Bin2GBKString(bytIn[:index])
	return
}

func GbkBytes2Str(bytin []byte) (out string) {
	count := len(bytin)
	index := 0
	for i := count - 1; i > 0; i-- {
		if bytin[i] != 0 {
			index = i + 1
			break
		}
	}
	out, _ = Bin2GBKString(bytin[:index])
	return
}

func Bin2GBKString(b []byte) (string, error) {
	if len(b) == 0 {
		return "", nil
	}

	gbkDecoder := simplifiedchinese.GBK.NewDecoder()

	bo, err := gbkDecoder.Bytes(b)
	if err != nil {
		return "", err
	}
	return string(bo), nil
}

func Str2GbkBytes(in string) (out []byte) {
	out, _ = simplifiedchinese.GBK.NewEncoder().Bytes([]byte(in))
	return
}
