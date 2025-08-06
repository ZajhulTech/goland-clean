package models

import (
	"time"
)

const TableNameReward = "public.reward"

// Reward mapped from table <reward>
type Reward struct {
	ID          int32     `gorm:"column:id;primaryKey;autoIncrement:true" json:"id"`
	CardID      int64     `gorm:"column:card_id;not null" json:"card_id"`
	Name        string    `gorm:"column:name;not null" json:"name"`
	Description string    `gorm:"column:description;not null" json:"description"`
	Created     time.Time `gorm:"column:created;not null" json:"created"`
	Modified    time.Time `gorm:"column:modified;not null" json:"modified"`
	EnabledDate time.Time `gorm:"column:enabled_date;not null" json:"enabled_date"`
	IsClaimed   bool      `gorm:"column:is_claimed;not null" json:"is_claimed"`
}

// TableName Reward's table name
func (*Reward) TableName() string {
	return TableNameReward
}
