package models

const TableNameBrand = "public.brand"

// Brand mapped from table <brand>
type Brand struct {
	ID          int16  `gorm:"column:id;primaryKey;autoIncrement:true" json:"id"`
	Description string `gorm:"column:description;not null" json:"description"`
	IsEnabled   bool   `gorm:"column:is_enabled;not null" json:"is_enabled"`
}

// TableName Brand's table name
func (*Brand) TableName() string {
	return TableNameBrand
}
