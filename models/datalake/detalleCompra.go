package models

import "cloud.google.com/go/civil"

const TableNameDetalleCompras = "CHILIM_Mobile_Detalle_Compras"

type DetalleCompra struct {
	Ticket         string         `bigquery:"ticket"`          // Código único del ticket
	CodigoProducto string         `bigquery:"codigo_producto"` // SKU o identificador del producto
	CantidadCompra int64          `bigquery:"cantidad_compra"` // Cantidad comprada
	ImporteCompra  float64        `bigquery:"importe_compra"`  // Monto total de la línea
	FechaCompra    civil.DateTime `bigquery:"fecha_compra"`    // Fecha y hora de la compra
}

// TableName returns the BigQuery table name for Compra.
func (*DetalleCompra) TableName() string {
	return TableNameDetalleCompras
}
