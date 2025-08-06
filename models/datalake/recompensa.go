package models

import (
	"cloud.google.com/go/civil"
)

const TableNameRecompensas = "CHILIM_Mobile_Recompensas"

// RecompensaRedimida representa la estructura de la tabla Recompensas en BigQuery.
type Recompensa struct {
	CodigoUsuario  string         `bigquery:"codigo_usuario"`  // Código único del usuario
	Recompensa     string         `bigquery:"recompensa"`      // Descripción de la recompensa
	FechaRedencion civil.DateTime `bigquery:"fecha_redencion"` // Fecha en la que se canjea la recompensa
}

// TableName retorna el nombre de la tabla de BigQuery para RecompensaRedimida.
func (*Recompensa) TableName() string {
	return TableNameRecompensas
}
