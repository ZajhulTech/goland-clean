package models

import (
	"time"
)

const TableNameTransaction = "public.transaction"

// Transaction mapped from table <transaction>
type Transaction struct {
	ID                      int64     `gorm:"column:id;primaryKey;autoIncrement:true" json:"id"`
	CardID                  int64     `gorm:"column:card_id;not null" json:"card_id"`
	AmountSold              float64   `gorm:"column:amount_sold;not null" json:"amount_sold"`
	PointsBeforeTransaction float64   `gorm:"column:points_before_transaction;not null" json:"points_before_transaction"`
	PointsRedeem            float64   `gorm:"column:points_redeem;not null" json:"points_redeem"`
	AmountPaid              float64   `gorm:"column:amount_paid;not null" json:"amount_paid"`
	StoreNumber             int32     `gorm:"column:store_number" json:"store_number"`
	StoreName               string    `gorm:"column:store_name;not null" json:"store_name"`
	Created                 time.Time `gorm:"column:created;not null" json:"created"`
	Points                  float64   `gorm:"column:points;not null" json:"points"`
	TicketNumber            string    `gorm:"column:ticket_number" json:"ticket_number"`
}

// TableName Transaction's table name
func (*Transaction) TableName() string {
	return TableNameTransaction
}
