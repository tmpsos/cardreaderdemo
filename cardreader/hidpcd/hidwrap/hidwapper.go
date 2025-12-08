package hidwrap

import (
	"encoding/hex"
	"fmt"
	"runtime"
	"time"

	"github.com/gogf/gf/frame/g"
	hid "github.com/sstallion/go-hid"
)

var (
	hHandle      *hid.Device
	hidLibInited bool
)

func hid_Init() (err error) {
	err = hid.Init()
	if err != nil {
		return
	}
	hidLibInited = true
	return
}

func Hid_Open() (err error) {
	var bFind bool
	var pcdPid int32

	if !hidLibInited {
		err = hid_Init()
		if err != nil {
			return err
		}
	}

	hid.Enumerate(hid.VendorIDAny, hid.ProductIDAny,
		func(info *hid.DeviceInfo) error {
			if bFind {
				return nil
			}
			if info.VendorID == 0x0610 && info.ProductID == 0x2010 {
				bFind = true
				pcdPid = 0x2010
				return nil
			}

			if info.VendorID == 0x0610 && info.ProductID == 0x2011 {
				bFind = true
				pcdPid = 0x2011
				return nil
			}

			return nil
		})

	if !bFind {
		return fmt.Errorf("dev not found")
	}

	hHandle, err = hid.OpenFirst(0x0610, uint16(pcdPid))
	if err != nil {
		return err
	}
	g.Log().Infof("pid: %02x", pcdPid)
	return nil
}

func Hid_Write(inData []uint8, dataLen uint16) (err error) {
	sendData := make([]byte, 65)
	copy(sendData[0:], inData[0:dataLen])
	_, err = hHandle.Write(sendData)
	if err != nil {
		return
	}
	return
}

func Hid_Read(outData *[]uint8, timeout time.Duration) (err error) {
	bytOut := make([]byte, 65)
	n, err := 0, nil

	if runtime.GOOS == "windows" {
		n, err = hHandle.Read(bytOut)
	} else {
		n, err = hHandle.ReadWithTimeout(bytOut, timeout)
	}

	if err != nil {
		return
	}
	if n < 10 {
		err = fmt.Errorf("pcd return data invalid, %s", hex.EncodeToString(bytOut))
		return
	}

	copy(*outData, bytOut[0:64])
	return
}

func Hid_Close() error {
	return hid.Exit()
}
