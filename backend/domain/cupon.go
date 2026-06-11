package domain

import (
	"time"

	"gorm.io/gorm"
)

type Cupon struct {
	gorm.Model
	Codigo           string    `gorm:"column:codigo;type:varchar(50);uniqueIndex;not null" json:"codigo"`
	TipoDescuento    string    `gorm:"column:tipo_descuento;type:enum('porcentaje','monto_fijo');not null" json:"tipo_descuento"`
	ValorDescuento   float64   `gorm:"column:valor_descuento;type:decimal(10,2);not null" json:"valor_descuento"`
	FechaVencimiento time.Time `gorm:"column:fecha_vencimiento;not null" json:"fecha_vencimiento"`
	LimiteUsos       int       `gorm:"column:limite_usos;not null" json:"limite_usos"`
	Activo           bool      `gorm:"column:activo;default:true;not null" json:"activo"`

	EventoID *uint   `gorm:"column:evento_id" json:"evento_id"`
	Evento   *Evento `gorm:"foreignKey:EventoID" json:"evento,omitempty"`

	Entradas []Entrada `gorm:"foreignKey:CuponID" json:"entradas,omitempty"`
}

func (Cupon) TableName() string {
	return "cupones"
}
