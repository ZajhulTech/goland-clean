package models

const TableNameProduct = "public.product"

// Product mapped from table <product>
type Product struct {
	ID            int64   `gorm:"column:id;primaryKey;autoIncrement:true" json:"id"`
	TransactionID int64   `gorm:"column:transaction_id;not null" json:"transaction_id"`
	Sku           string  `gorm:"column:sku;not null" json:"sku"`
	Description   string  `gorm:"column:description;not null" json:"description"`
	Quantity      int32   `gorm:"column:quantity;not null" json:"quantity"`
	Price         float64 `gorm:"column:price;not null" json:"price"`
	Amount        float64 `gorm:"column:amount;not null" json:"amount"`
}

// TableName Product's table name
func (*Product) TableName() string {
	return TableNameProduct
}
