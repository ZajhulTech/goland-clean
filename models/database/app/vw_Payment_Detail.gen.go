package models

import (
	"time"
)

const TableNameVwPaymentDetail = "public.vw_payment_detail"

type VwPaymentDetail struct {
	ID             int64      `gorm:"column:id" json:"id"`
	Ticket         string     `gorm:"column:ticket" json:"ticket"`
	CodigoProducto string     `gorm:"column:codigo_producto" json:"codigo_producto"`
	CantidadCompra int        `gorm:"column:cantidad_compra" json:"cantidad_compra"`
	ImporteCompra  float64    `gorm:"column:importe_compra" json:"importe_compra"`
	FechaCompra    *time.Time `gorm:"column:fecha_compra" json:"fecha_compra"`
}

// TableName specifies the database view name for GORM
func (*VwPaymentDetail) TableName() string {
	return TableNameVwPaymentDetail
}
