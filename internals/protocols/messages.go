package protocols

import "time"

type TxnId string
type SubTxnId string
type ReactorId string

type SubTransaction struct {
	TxnId	  TxnId
	SubTxnId  SubTxnId
	ReactorId ReactorId
	Ops 	[]Operation
	Timestamp time.Time
}

type Operation struct {
	OpType string
	Key    string
	Value  []byte
}