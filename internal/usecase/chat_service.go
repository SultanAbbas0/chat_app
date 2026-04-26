package usecase

import (
	"strconv"
	"sync"

	"github.com/SultanAbbas0/chat-app/internal/domain"
)

type joinCmd struct {
	room       string
	subscriber Subscriber
}
type leaveCmd struct {
	room       string
	subscriber Subscriber
}
type publishCmd struct {
	message domain.Message
}

type ChatService struct {
	join    chan joinCmd
	leave   chan leaveCmd
	publish chan publishCmd

	mu    sync.RWMutex
	rooms map[string]map[string]Subscriber
}

func NewChatService() *ChatService {
	return &ChatService{
		join:    make(chan joinCmd),
		leave:   make(chan leaveCmd),
		publish: make(chan publishCmd),
		rooms:   make(map[string]map[string]Subscriber),
	}
}

func (s *ChatService) Run() {
	for {
		select {
		case cmd := <-s.join:
			s.mu.Lock()
			if s.rooms[cmd.room] == nil {
				s.rooms[cmd.room] = make(map[string]Subscriber)
			}
			s.rooms[cmd.room][cmd.subscriber.ID()] = cmd.subscriber
			s.mu.Unlock()
		case cmd := <-s.leave:
			s.mu.Lock()
			if s.rooms[cmd.room] != nil {
				delete(s.rooms[cmd.room], cmd.subscriber.ID())
				if len(s.rooms[cmd.room]) == 0 {
					delete(s.rooms, cmd.room)
				}
			}
			s.mu.Unlock()
		case cmd := <-s.publish:
			s.mu.RLock()
			room := strconv.FormatUint(uint64(cmd.message.ConversationID), 10)
			if subscribers, ok := s.rooms[room]; ok {
				for _, subscriber := range subscribers {
					subscriber.Send(cmd.message)
				}
			}
			s.mu.RUnlock()
		}
	}
}

func (s *ChatService) Join(room string, subscriber Subscriber) {
	s.join <- joinCmd{room: room, subscriber: subscriber}
}

func (s *ChatService) Leave(room string, subscriber Subscriber) {
	s.leave <- leaveCmd{room: room, subscriber: subscriber}
}

func (s *ChatService) Publish(message domain.Message) {
	s.publish <- publishCmd{message: message}
}
