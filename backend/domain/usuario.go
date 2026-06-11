package domain

import "gorm.io/gorm"

type Usuario struct {
	gorm.Model
	Nombre   string    `gorm:"column:nombre;type:varchar(100);not null" json:"nombre"`
	Email    string    `gorm:"column:email;type:varchar(150);uniqueIndex;not null" json:"email"`
	Password string    `gorm:"column:password;type:varchar(255);not null" json:"-"`
	Rol      string    `gorm:"column:rol;type:enum('cliente','administrador');default:'cliente';not null" json:"rol"`
	Entradas []Entrada `gorm:"foreignKey:UsuarioID" json:"entradas,omitempty"`
}

func (Usuario) TableName() string {
	return "usuarios"
}
