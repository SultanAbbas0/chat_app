package usecase

import "github.com/SultanAbbas0/chat-app/internal/domain"

type Subscriber interface {
	ID() string
	Send(domain.Message) error
}
