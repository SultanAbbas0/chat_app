package domain

import "gorm.io/gorm"

type Conversation struct {
	gorm.Model
	Title string `gorm:"not null"`
	Type  string `gorm:"not null"`
	Users []User `gorm:"many2many:conversation_users;"`
}
