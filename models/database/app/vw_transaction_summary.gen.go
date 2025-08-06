package models

import (
	"time"
)

const TableNameVwTransactionSummary = "public.vw_transaction_summary"

// VwTransactionSummary mapped from view <vw_transaction_summary>
type VwTransactionSummary struct {
	ID               int64      `gorm:"column:id" json:"id"`
	CodigoUsuario    string     `gorm:"column:codigo_usuario" json:"codigo_usuario"`
	Monto            float64    `gorm:"column:monto" json:"monto"`
	HuellasPorCompra float64    `gorm:"column:huellas_por_compra" json:"huellas_por_compra"`
	HuellasRedimidas float64    `gorm:"column:huellas_redimidas" json:"huellas_redimidas"`
	Tienda           string     `gorm:"column:tienda" json:"tienda"`
	FechaCompra      *time.Time `gorm:"column:fecha_compra" json:"fecha_compra"`
	FechaCreacion    *time.Time `gorm:"column:fecha_creacion" json:"fecha_creacion"`
	Ticket           string     `gorm:"column:ticket" json:"ticket"`
	Cantidad         int        `gorm:"column:cantidad" json:"cantidad"`
}

// TableName VwTransactionSummary's table name
func (*VwTransactionSummary) TableName() string {
	return TableNameVwTransactionSummary
}
