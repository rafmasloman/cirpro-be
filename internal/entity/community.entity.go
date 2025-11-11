package entity

import (
	"time"

	"gorm.io/gorm"
)

type Community struct {
	gorm.Model
	Name        string `gorm:"column:name"`
	Description string `gorm:"column:description"`
	GroupType   string `gorm:"column:group_type"`
	Logo        string `gorm:"column:logo"`
	CreatedBy   uint

	// Relations
	Creator User      `gorm:"foreignKey:CreatedBy"`
	User    []User    `gorm:"many2many:community_users"`
	Message []Message `gorm:"foreignKey:CommunityID"`
}

type CommunityUser struct {
	UserID      uint   `gorm:"primaryKey"`
	CommunityID uint   `gorm:"primaryKey"`
	Role        string // member, admin, owner
	JoinedAt    time.Time
}
