package models

import (
	"time"
)

const TableNameVconsolidateduser = "public.vw_consolidated_user"

// VwConsolidatedUser mapped from table <vconsolidatedusers>
type VwConsolidatedUser struct {
	ID              int64      `gorm:"column:id" json:"id"`
	CodigoUsuario   string     `gorm:"column:codigo_usuario" json:"codigo_usuario"`
	Correo          string     `gorm:"column:correo" json:"correo"`
	Nombre          string     `gorm:"column:nombre" json:"nombre"`
	Apellidos       string     `gorm:"column:apellidos" json:"apellidos"`
	Genero          string     `gorm:"column:genero" json:"genero"`
	FechaNacimiento *time.Time `gorm:"column:fecha_nacimiento" json:"fecha_nacimiento"`
	FechaCreacion   *time.Time `gorm:"column:fecha_creacion" json:"fecha_creacion"`
	Celular         string     `gorm:"column:celular" json:"celular"`
}

// TableName Vconsolidateduser's table name
func (*VwConsolidatedUser) TableName() string {
	return TableNameVconsolidateduser
}
