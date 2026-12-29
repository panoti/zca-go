package api

import (
	"cmp"
	"context"
	"encoding/json"

	"github.com/panoti/zca-go/model"
)

// CatalogResponse is the answer after a catalog was saved.
type CatalogResponse struct {
	Item             model.CatalogItem `json:"item"`
	VersionLsCatalog model.Int         `json:"version_ls_catalog"`
	VersionCatalog   model.Int         `json:"version_catalog"`
}

// CreateCatalog makes a list of products, for business accounts.
func (c *Client) CreateCatalog(ctx context.Context, name string) (CatalogResponse, error) {
	return invoke[CatalogResponse](ctx, c, call{service: "catalog", path: "/api/prodcatalog/catalog/create", post: true, params: map[string]any{
		"catalog_name": name, "catalog_photo": "",
	}})
}

// UpdateCatalog renames a list of products.
func (c *Client) UpdateCatalog(ctx context.Context, catalogID model.ID, name string) (CatalogResponse, error) {
	return invoke[CatalogResponse](ctx, c, call{service: "catalog", path: "/api/prodcatalog/catalog/update", post: true, params: map[string]any{
		"catalog_id": catalogID, "catalog_name": name, "catalog_photo": "",
	}})
}

// DeleteCatalog deletes a list of products.
func (c *Client) DeleteCatalog(ctx context.Context, catalogID model.ID) error {
	return c.do(ctx, call{service: "catalog", path: "/api/prodcatalog/catalog/delete", post: true, params: map[string]any{
		"catalog_id": catalogID,
	}})
}

// CatalogListOptions choose a page. The first Page is 0. Limit 0 means the usual number, LastProductID "" none.
type CatalogListOptions struct {
	Limit         int
	LastProductID model.ID
	Page          int
}

// CatalogList is one page of our lists of products.
type CatalogList struct {
	Items   []model.CatalogItem `json:"items"`
	Version model.Int           `json:"version"`
	HasMore model.Int           `json:"has_more"`
}

// GetCatalogList returns our lists of products, usually 20.
func (c *Client) GetCatalogList(ctx context.Context, options CatalogListOptions) (CatalogList, error) {
	return invoke[CatalogList](ctx, c, call{service: "catalog", path: "/api/prodcatalog/catalog/list", post: true, params: map[string]any{
		"version_list_catalog": 0,
		"limit":                cmp.Or(options.Limit, 20),
		"last_product_id":      json.Number(cmp.Or(options.LastProductID, "-1")),
		"page":                 options.Page,
	}})
}

// RegisterCatalog turns the product lists of our account on or off.
func (c *Client) RegisterCatalog(ctx context.Context, enable bool) error {
	return c.do(ctx, call{service: "catalog", path: "/api/prodcatalog/catalog/register", post: true, params: map[string]any{
		"enable": oneIf(enable),
	}})
}
