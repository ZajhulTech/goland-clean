package models

import (
	"cloud.google.com/go/civil"
)

const TableNameCompras = "CHILIM_Mobile_Compras"

// Compra representa la estructura de la tabla Compras en BigQuery.
type Compra struct {
	CodigoUsuario    string         `bigquery:"codigo_usuario"`
	Monto            float64        `bigquery:"monto"`
	HuellasPorCompra int64          `bigquery:"huellas_por_compra"`
	HuellasRedimidas int64          `bigquery:"huellas_redimidas"`
	Tienda           string         `bigquery:"tienda"`
	FechaCompra      civil.DateTime `bigquery:"fecha_compra"`
	FechaCreacion    civil.DateTime `bigquery:"fecha_creacion"`
	Ticket           string         `bigquery:"ticket"`
	Cantidad         int64          `bigquery:"cantidad"`
}

// TableName returns the BigQuery table name for Compra.
func (*Compra) TableName() string {
	return TableNameCompras
}
