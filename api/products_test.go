package api

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/panoti/zca-go/model"
)

type testProduct struct {
	CatalogID, ProductID            model.ID
	ProductName, Price, Description string
	CreateTime                      int64
	ProductPhotos                   []string `json:"product_photos"`
}

func (p testProduct) options() ProductOptions {
	return ProductOptions{Name: p.ProductName, Price: p.Price, Description: p.Description, Photos: p.ProductPhotos}
}

func TestProductFiles(t *testing.T) {
	client, sent := newRecordedClient(t)
	sent.answerWith(json.RawMessage(`{"hdUrl":"https://photo.zalo.test/h"}`), false)
	files := []model.AttachmentSource{{Name: "a.jpg", Data: []byte("a")}, {Name: "b.jpg", Data: []byte("b")}}
	if _, err := client.CreateProductCatalog(t.Context(), ProductOptions{Name: "made up", Files: files}, "9995"); err != nil {
		t.Fatal(err)
	}
	if len(sent.requests) != 3 {
		t.Fatal("not every file was uploaded:", len(sent.requests))
	}
	params := string(openParams(t, sent.requests[2]).Params)
	if !strings.Contains(params, `"product_photos":["https://photo.zalo.test/h","https://photo.zalo.test/h"]`) {
		t.Error(params)
	}
}
