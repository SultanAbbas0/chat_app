package domain

import "gorm.io/gorm"

type Message struct {
	gorm.Model
	Content        string `gorm:"type:text;not null"`
	SenderID       uint
	ConversationID uint
	Sender         User         `gorm:"foreignKey:SenderID"`
	Conversation   Conversation `gorm:"foreignKey:ConversationID"`
}
