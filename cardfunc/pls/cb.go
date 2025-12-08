package pls

import "cardreaderdemo/client/v8client/model"

type DecrytFunc func(bytin, bytmac []byte) (bytou []byte, err error)
type UserInfoDecrytFunc func(bytin, bytmac []byte) (bytou []byte, res *model.GetIdentityInfoRes, err error)
type PayInfoDecrytFunc func(bytin, bytmac []byte) (bytou []byte, res *model.GetTransactionInfoRes, err error)
