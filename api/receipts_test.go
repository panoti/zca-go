package api

import (
	"github.com/panoti/zca-go/model"
)

func (a arguments) refs(i int) (list []model.MessageRef) {
	if string(a.list[i]) == `"many"` {
		return make([]model.MessageRef, maxReceipts+1)
	}
	a.read(i, &list)
	return list
}
