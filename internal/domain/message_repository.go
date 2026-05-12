package domain

type MessageRepository interface {
	CreateMessage(message *Message) (*Message, error)
	GetMessagesByConversationID(conversationID uint) ([]Message, error)
}
