package domain

import "gorm.io/gorm"

type Message struct {
	gorm.Model
	Content        string       `gorm:"type:text;not null"`
	SenderID       uint         `gorm:"type:text;not null"`
	ConversationID uint         `gorm:"type:text;not null"`
	Sender         User         `gorm:"foreignKey:SenderID"`
	Conversation   Conversation `gorm:"foreignKey:ConversationID"`
}
