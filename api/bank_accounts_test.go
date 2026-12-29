package api

import (
	"github.com/panoti/zca-go/model"
)

type testBankAccount struct {
	AccountID               int
	BinBank                 model.BinBankCard
	NumAccBank, NameAccBank string
}

func (b testBankAccount) options() BankAccountOptions {
	return BankAccountOptions{Bank: b.BinBank, Number: b.NumAccBank, Holder: b.NameAccBank}
}
