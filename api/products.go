package api

import (
	"cmp"
	"context"
	"errors"

	"github.com/panoti/zca-go/model"
)

// ProductOptions describe a product.
type ProductOptions struct {
	Name, Price, Description string
	// Photos are addresses that UploadProductPhoto returned, at most 5.
	Photos []string
	// Files are pictures to upload first. They are only used without Photos.
	Files []model.AttachmentSource
}

// ProductResponse is the answer after a product was saved.
type ProductResponse struct {
	Item             model.ProductCatalogItem `json:"item"`
	VersionLsCatalog model.Int                `json:"version_ls_catalog"`
	VersionCatalog   model.Int                `json:"version_catalog"`
}

// CreateProductCatalog adds a product to a catalog.
func (c *Client) CreateProductCatalog(ctx context.Context, options ProductOptions, catalogID model.ID) (ProductResponse, error) {
	return c.saveProduct(ctx, "/api/prodcatalog/product/create", options, map[string]any{
		"catalog_id": catalogID, "create_time": c.s.Now().UnixMilli(),
	})
}

// UpdateProductCatalog changes a product. All of options is written. createTime is the one the product has.
func (c *Client) UpdateProductCatalog(ctx context.Context, productID model.ID, options ProductOptions, createTime int64, catalogID model.ID) (ProductResponse, error) {
	return c.saveProduct(ctx, "/api/prodcatalog/product/update", options, map[string]any{
		"catalog_id": catalogID, "create_time": createTime, "product_id": productID,
	})
}

func (c *Client) saveProduct(ctx context.Context, path string, options ProductOptions, params map[string]any) (ProductResponse, error) {
	photos := append([]string{}, options.Photos...)
	if max(len(photos), len(options.Files)) > 5 {
		return ProductResponse{}, errors.New("zalo: a product has at most 5 pictures")
	}
	// zca-js means to do the same, but never uploads the files.
	if len(photos) == 0 {
		for _, file := range options.Files {
			photo, err := c.UploadProductPhoto(ctx, file)
			if err != nil {
				return ProductResponse{}, err
			}
			photos = append(photos, cmp.Or(photo.NormalURL, photo.HDURL))
		}
	}
	params["product_name"], params["price"], params["description"] = options.Name, options.Price, options.Description
	params["product_photos"], params["currency_unit"] = photos, "₫"
	return invoke[ProductResponse](ctx, c, call{service: "catalog", path: path, post: true, params: params})
}

// DeletedProducts is the answer of DeleteProductCatalog.
type DeletedProducts struct {
	Item             []model.ID `json:"item"`
	VersionLsCatalog model.Int  `json:"version_ls_catalog"`
	VersionCatalog   model.Int  `json:"version_catalog"`
}

// DeleteProductCatalog deletes products from a catalog.
func (c *Client) DeleteProductCatalog(ctx context.Context, productIDs []model.ID, catalogID model.ID) (DeletedProducts, error) {
	return invoke[DeletedProducts](ctx, c, call{service: "catalog", path: "/api/prodcatalog/product/mdelete", post: true, params: map[string]any{
		"product_ids": productIDs, "catalog_id": catalogID,
	}})
}

// ProductList is one page of products.
type ProductList struct {
	Items   []model.ProductCatalogItem `json:"items"`
	Version model.Int                  `json:"version"`
	HasMore model.Int                  `json:"has_more"`
}

// GetProductCatalogList returns the products of a catalog, usually 100. versionCatalog 0 means the newest.
func (c *Client) GetProductCatalogList(ctx context.Context, catalogID model.ID, options CatalogListOptions, versionCatalog int) (ProductList, error) {
	params := map[string]any{
		"catalog_id":      catalogID,
		"limit":           cmp.Or(options.Limit, 100),
		"version_catalog": versionCatalog,
		"last_product_id": -1,
		"page":            options.Page,
	}
	if options.LastProductID != "" {
		params["last_product_id"] = options.LastProductID
	}
	return invoke[ProductList](ctx, c, call{service: "catalog", path: "/api/prodcatalog/product/list", post: true, params: params})
}
