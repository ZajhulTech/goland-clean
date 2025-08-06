package models

import (
	"time"
)

const TableNameCustomer = "public.customer"

// Customer mapped from table <customer>
type Customer struct {
	ID               int64     `gorm:"column:id;primaryKey;autoIncrement:true" json:"id"`
	BrandID          int16     `gorm:"column:brand_id;not null" json:"brand_id"`
	GenderID         int16     `gorm:"column:gender_id;not null" json:"gender_id"`
	Name             string    `gorm:"column:name;not null" json:"name"`
	LastName         string    `gorm:"column:last_name;not null" json:"last_name"`
	Birthdate        time.Time `gorm:"column:birthdate;not null" json:"birthdate"`
	Created          time.Time `gorm:"column:created;not null" json:"created"`
	Modified         time.Time `gorm:"column:modified" json:"modified"`
	CustomerStatusID int16     `gorm:"column:customer_status_id;not null" json:"customer_status_id"`
	Email            string    `gorm:"column:email;not null" json:"email"`
	WhatsappNumber   string    `gorm:"column:whatsapp_number;not null" json:"whatsapp_number"`
}

// TableName Customer's table name
func (*Customer) TableName() string {
	return TableNameCustomer
}
