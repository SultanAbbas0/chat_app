package ws

import (
	"errors"
	"strconv"

	"sync/atomic"

	"github.com/SultanAbbas0/chat-app/internal/domain"
	"github.com/SultanAbbas0/chat-app/internal/usecase"
	"github.com/gorilla/websocket"
)

type Client struct {
	conn   *websocket.Conn
	send   chan domain.Message
	room   string
	id     string
	chat   *usecase.ChatService
	closed atomic.Bool
}

func NewClient(conn *websocket.Conn, room string, id string, chat *usecase.ChatService) *Client {
	return &Client{
		conn: conn,
		send: make(chan domain.Message),
		room: room,
		id:   id,
		chat: chat,
	}
}

func (c *Client) ID() string {
	return c.id
}
func (c *Client) Send(msg domain.Message) error {
	if c.closed.Load() {
		return errors.New("client closed")
	}
	select {
	case c.send <- msg:
		return nil
	default:
		// queue full => client too slow; you can disconnect or drop
		return errors.New("client send queue full")
	}

}

func (c *Client) close() {
	if c.closed.Swap(true) {
		return
	}
	close(c.send)
	_ = c.conn.Close()
}

func (c *Client) ReadPump() {
	defer func() {
		// triggers leaving the room in Run()
	}()
	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}

		conversationID, _ := strconv.ParseUint(c.room, 10, 64)
		senderID, _ := strconv.ParseUint(c.id, 10, 64)
		msg := domain.Message{
			Content:        string(data), // TODO: fix this
			SenderID:       uint(senderID),
			ConversationID: uint(conversationID),
		}
		c.chat.Publish(msg)
	}
}

func (c *Client) WritePump() {

	for msg := range c.send {
		if err := c.conn.WriteJSON(msg); err != nil {
			return
		}
	}
}

func (c *Client) Run() {
	c.chat.Join(c.room, c)
	go c.WritePump()
	c.ReadPump()
	c.chat.Leave(c.room, c)
	c.close()

}
