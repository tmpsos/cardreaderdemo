package utils

import "encoding/binary"

func Crc16(input []byte) (out uint16) {
	len := uint32(len(input))
	temp := uint32(0x6363)

	for i := uint32(0); i < len; i++ {
		temp ^= uint32(input[i])
		for j := 0; j < 8; j++ {
			if (temp & 0x0001) != 0 {
				temp = (temp >> 1) ^ 0x8408
			} else {
				temp = temp >> 1
			}
		}
	}

	Crc16 := make([]byte, 2)
	Crc16[0] = (byte)(temp)
	Crc16[1] = (byte)(temp >> 8)

	out = binary.BigEndian.Uint16(Crc16[:])
	return
}
