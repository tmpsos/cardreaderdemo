package pls

import "cardreaderdemo/client/v8client"

var (
	_pls  pls
	_init = false
	_mock = true
)

type pls struct {
	C v8client.ClientApi
}

func SetClient(c v8client.ClientApi) {
	_pls.C = c
	_init = true
	_mock = false
}
