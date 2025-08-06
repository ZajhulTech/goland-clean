package models

import (
	"cloud.google.com/go/civil"
)

const TableNameVerificationCode = "CHILIM_Mobile_Usuarios"

type Usuario struct {
	CodigoUsuario   string         `bigquery:"codigo_usuario"`
	Correo          string         `bigquery:"correo"`
	Nombre          string         `bigquery:"nombre"`
	Apellidos       string         `bigquery:"apellidos"`
	Genero          string         `bigquery:"genero"`
	FechaNacimiento civil.Date     `bigquery:"fecha_nacimiento"`
	FechaCreacion   civil.DateTime `bigquery:"fecha_creacion"`
	Celular         string         `bigquery:"celular"`
}

// TableName VerificationCode's table name
func (*Usuario) TableName() string {
	return TableNameVerificationCode
}
