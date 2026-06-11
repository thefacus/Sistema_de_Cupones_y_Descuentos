package domain

import "gorm.io/gorm"

type Categoria struct {
	gorm.Model
	Nombre  string   `gorm:"column:nombre;type:varchar(100);uniqueIndex;not null" json:"nombre"`
	Eventos []Evento `gorm:"foreignKey:CategoriaID" json:"eventos,omitempty"`
}

func (Categoria) TableName() string {
	return "categorias"
}
