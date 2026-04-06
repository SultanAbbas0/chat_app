package domain

import "gorm.io/gorm"

type ConversationUser struct {
	gorm.Model
	UserID         uint
	ConversationID uint
}
