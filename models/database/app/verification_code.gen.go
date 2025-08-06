package models

import (
	"time"
)

const TableNameVerificationCode = "public.verification_code"

// VerificationCode mapped from table <verification_code>
type VerificationCode struct {
	BrandID    int16     `gorm:"column:brand_id;primaryKey" json:"brand_id"`
	Email      string    `gorm:"column:email;primaryKey" json:"email"`
	Code       string    `gorm:"column:code;not null" json:"code"`
	Created    time.Time `gorm:"column:created;not null" json:"created"`
	Modified   time.Time `gorm:"column:modified" json:"modified"`
	IsVerified bool      `gorm:"column:is_verified;not null" json:"is_verified"`
}

// TableName VerificationCode's table name
func (*VerificationCode) TableName() string {
	return TableNameVerificationCode
}
