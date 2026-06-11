package domain

import (
	"time"

	"gorm.io/gorm"
)

type Evento struct {
	gorm.Model
	Titulo      string    `gorm:"column:titulo;type:varchar(150);not null" json:"titulo"`
	Descripcion string    `gorm:"column:descripcion;type:text" json:"descripcion"`
	FechaHora   time.Time `gorm:"column:fecha_hora;not null" json:"fecha_hora"`
	Duracion    int       `gorm:"column:duracion;not null" json:"duracion"`
	Lugar       string    `gorm:"column:lugar;type:varchar(150);not null" json:"lugar"`
	Cupo        int       `gorm:"column:cupo;not null" json:"cupo"`
	Precio      float64   `gorm:"column:precio;type:decimal(10,2);not null" json:"precio"`
	ImagenURL   string    `gorm:"column:imagen_url;type:varchar(255)" json:"imagen_url"`
	Estado      string    `gorm:"column:estado;type:enum('activo','cancelado','finalizado');default:'activo';not null" json:"estado"`

	CategoriaID uint      `gorm:"column:categoria_id;not null" json:"categoria_id"`
	Categoria   Categoria `gorm:"foreignKey:CategoriaID" json:"categoria,omitempty"`

	Entradas []Entrada `gorm:"foreignKey:EventoID" json:"entradas,omitempty"`
	Cupones  []Cupon   `gorm:"foreignKey:EventoID" json:"cupones,omitempty"`
}

func (Evento) TableName() string {
	return "eventos"
}
