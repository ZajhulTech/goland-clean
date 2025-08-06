package models

import (
	"time"
)

const TableNameCard = "public.card"

// Card mapped from table <card>
type Card struct {
	ID                int64     `gorm:"column:id;primaryKey;autoIncrement:true" json:"id"`
	CustomerID        int64     `gorm:"column:customer_id;not null" json:"customer_id"`
	CardNumber        string    `gorm:"column:card_number;not null" json:"card_number"`
	Level             int32     `gorm:"column:level;not null" json:"level"`
	Points            float64   `gorm:"column:points;not null" json:"points"`
	ExpirationDate    time.Time `gorm:"column:expiration_date;not null" json:"expiration_date"`
	Created           time.Time `gorm:"column:created;not null" json:"created"`
	IsEnabled         bool      `gorm:"column:is_enabled;not null" json:"is_enabled"`
	ConditionalPoints float64   `gorm:"column:conditional_points" json:"conditional_points"`
}

// TableName Card's table name
func (*Card) TableName() string {
	return TableNameCard
}
