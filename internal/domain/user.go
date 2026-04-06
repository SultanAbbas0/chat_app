package domain

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username     string `gorm:"unique;not null"`
	Email        string `gorm:"unique;not null"`
	Status       string `gorm:"type:status;default:'inactive'"`
	LastSeenAt   time.Time
	PasswordHash string `gorm:"not null"`

	Profile       *Profile       `gorm:"constraint:OnDelete:CASCADE;"`
	Conversations []Conversation `gorm:"many2many:conversation_users;"`
}
