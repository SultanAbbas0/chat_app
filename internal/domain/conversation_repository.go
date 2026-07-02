package domain

import "gorm.io/gorm"

type ConversationRepository interface {
	CreateConversationTx(tx *gorm.DB, participantIDs []uint) (*Conversation, error)
	ConversationExistsTx(tx *gorm.DB, userID1, userID2 uint) (bool, error)
	GetPrivateConversationID(userID1, userID2 uint) (*Conversation, error)
	ChangeConversationTitle(conversationID uint, newTitle string) error
}
