package domain

import (
	"gorm.io/gorm"
)

type FriendshipsRepository interface {
	AddFriendTx(tx *gorm.DB, userID, friendID uint) error
	RemoveFriend(userID, friendID uint) error
	AcceptFriendRequestTx(tx *gorm.DB, requestID uint) error
	RejectFriendRequest(requestID uint) error
	GetRequests(userID uint) ([]FriendshipRequest, error)
	AreFriends(userID1, userID2 uint) (bool, error)
	PendingRequestExists(userID1, userID2 uint) (bool, error)
	IncomingRequests(userID uint) ([]FriendshipRequest, error)
	GetFriends(userID uint) ([]User, error)
	GetFriendshipRequestTx(tx *gorm.DB, requestID uint) (*FriendshipRequest, error)
}
