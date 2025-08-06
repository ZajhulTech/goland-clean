package models

import "time"

const TableNameVwRewardRedeemed = "public.vw_reward_redeemed"

// VwRewardRedeemed mapea la vista vw_reward_redeemed de PostgreSQL.
type VwRewardRedeemed struct {
	ID             int64      `gorm:"column:id" json:"id"`
	CodigoUsuario  string     `gorm:"column:codigo_usuario" json:"codigo_usuario"`
	Recompensa     string     `gorm:"column:recompensa" json:"recompensa"`
	FechaRedencion *time.Time `gorm:"column:fecha_redencion" json:"fecha_redencion"`
}

// TableName retorna el nombre de la vista en la base de datos.
func (*VwRewardRedeemed) TableName() string {
	return TableNameVwRewardRedeemed
}
