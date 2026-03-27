package domain

import "time"

type User struct {
	ID           uint   `gorm:"primaryKey"`
	Username     string `gorm:"unique;not null"`
	Email        string `gorm:"unique;not null"`
	Status       string `gorm:"type:status;default:'inactive'"`
	LastSeenAt   time.Time
	PasswordHash string `gorm:"not null"`
}
