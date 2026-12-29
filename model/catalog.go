package model

// CatalogItem is a list of products of a business account.
type CatalogItem struct {
	ID        ID     `json:"id"`
	Name      string `json:"name"`
	Version   Int    `json:"version"`
	OwnerID   ID     `json:"ownerId"`
	IsDefault Int    `json:"isDefault"`
	// Path comes after "https://catalog.zalo.me/".
	Path         string    `json:"path"`
	CatalogPhoto string    `json:"catalogPhoto"`
	TotalProduct Int       `json:"totalProduct"`
	CreatedTime  Timestamp `json:"created_time"`
}

// ProductCatalogItem is a product in a catalog.
type ProductCatalogItem struct {
	Price       ID     `json:"price"`
	Description string `json:"description"`
	// Path comes after "https://catalog.zalo.me/".
	Path          string    `json:"path"`
	ProductID     ID        `json:"product_id"`
	ProductName   string    `json:"product_name"`
	CurrencyUnit  string    `json:"currency_unit"`
	ProductPhotos []string  `json:"product_photos"`
	CreateTime    Timestamp `json:"create_time"`
	CatalogID     ID        `json:"catalog_id"`
	OwnerID       ID        `json:"owner_id"`
}
