package utils

import (
	"fmt"
	"testing"
)

func TestStr2GbkBytes(t *testing.T) {
	bytIn := Str2GbkBytes("啥bout")

	sou := GbkBytes2Str(bytIn)
	fmt.Println(sou)
}
