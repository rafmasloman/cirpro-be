package entity

import (
	"time"

	"gorm.io/gorm"
)

type Message struct {
	gorm.Model
	Message     string    `gorm:"column:message"`
	SendTime    time.Time `gorm:"column:send_time"`
	CommunityID uint
	UserID      uint

	// Relations
	Community Community `gorm:"foreignKey:CommunityID"`
	User      User      `gorm:"foreignKey:UserID"`
}
