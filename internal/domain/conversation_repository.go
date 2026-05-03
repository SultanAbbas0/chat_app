package domain

import "gorm.io/gorm"

type ConversationRepository interface {
	CreateConversationTx(tx *gorm.DB, participantIDs []uint) (*Conversation, error)
}
