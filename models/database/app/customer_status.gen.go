package models

const TableNameCustomerStatus = "public.customer_status"

// CustomerStatus mapped from table <customer_status>
type CustomerStatus struct {
	ID          int16  `gorm:"column:id;primaryKey;autoIncrement:true" json:"id"`
	Description string `gorm:"column:description;not null" json:"description"`
	IsEnabled   bool   `gorm:"column:is_enabled;not null" json:"is_enabled"`
}

// TableName CustomerStatus's table name
func (*CustomerStatus) TableName() string {
	return TableNameCustomerStatus
}
