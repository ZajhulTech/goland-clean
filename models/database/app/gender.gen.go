package models

const TableNameGender = "public.gender"

// Gender mapped from table <gender>
type Gender struct {
	ID          int16  `gorm:"column:id;primaryKey;autoIncrement:true" json:"id"`
	Description string `gorm:"column:description;not null" json:"description"`
	IsEnabled   bool   `gorm:"column:is_enabled;not null;default:true" json:"is_enabled"`
}

// TableName Gender's table name
func (*Gender) TableName() string {
	return TableNameGender
}
