package domain

import "gorm.io/gorm"

type Entrada struct {
	gorm.Model
	PrecioFinal float64 `gorm:"column:precio_final;type:decimal(10,2);not null" json:"precio_final"`
	Estado      string  `gorm:"column:estado;type:enum('activa','cancelada');default:'activa';not null" json:"estado"`

	UsuarioID uint    `gorm:"column:usuario_id;not null" json:"usuario_id"`
	Usuario   Usuario `gorm:"foreignKey:UsuarioID" json:"usuario,omitempty"`

	EventoID uint   `gorm:"column:evento_id;not null" json:"evento_id"`
	Evento   Evento `gorm:"foreignKey:EventoID" json:"evento,omitempty"`

	CuponID *uint  `gorm:"column:cupon_id" json:"cupon_id"`
	Cupon   *Cupon `gorm:"foreignKey:CuponID" json:"cupon,omitempty"`
}

func (Entrada) TableName() string {
	return "entradas"
}
