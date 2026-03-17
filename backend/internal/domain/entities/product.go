package entities

type ProductType string

const (
	ProductTypeFood  ProductType = "food"
	ProductTypeGoods ProductType = "goods"
	ProductTypeDrink ProductType = "drink"
)

type Product struct {
	ID       int64       `json:"id"`
	Name     string      `json:"name"`
	SKU      string      `json:"sku"`
	Type     ProductType `json:"type"`
	Price    int64       `json:"price"`
	IsActive bool        `json:"is_active"`
}
