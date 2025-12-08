package hidpcd

import (
	"cardreaderdemo/cardreader/hidpcd/hidwrap"
	"fmt"
	"time"
)

type CardReader_Hid struct {
}

func (s *CardReader_Hid) Open() (err error) {
	err = hidwrap.Hid_Open()
	return
}

func (s *CardReader_Hid) Close() (err error) {
	err = hidwrap.Hid_Close()
	return
}

func (s *CardReader_Hid) Write(in []byte) (out []byte, err error) {
	inData := in
	ou := make([]byte, 512)
	timeout := time.Millisecond * 1000

	err = hidwrap.Hid_Write(inData, uint16(len(inData)))
	if err != nil {
		return
	}

	err = hidwrap.Hid_Read(&ou, timeout)
	if err != nil {
		err = fmt.Errorf("hid read err, %v", err)
		return
	}

	out = ou
	return
}

func (s *CardReader_Hid) WriteNoWait(in []byte) (err error) {
	inData := in

	err = hidwrap.Hid_Write(inData, uint16(len(inData)))
	if err != nil {
		return
	}

	return
}
