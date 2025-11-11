package entity

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Firstname string `gorm:"column:firstname"`
	Lastname  string `gorm:"column:lastname"`
	Username  string `gorm:"column:username;unique"`
	Password  string `gorm:"column:password"`

	// Relations
	Messages    []Message   `gorm:"foreignKey:UserID"`
	Communities []Community `gorm:"many2many:community_users"`
}
