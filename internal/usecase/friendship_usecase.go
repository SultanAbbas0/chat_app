package usecase

import (
	"errors"

	"github.com/SultanAbbas0/chat-app/internal/domain"
	"gorm.io/gorm"
)

type FriendshipUseCase struct {
	db               *gorm.DB
	friendshipsRepo  domain.FriendshipsRepository
	conversationRepo domain.ConversationRepository
}

func NewFriendshipUseCase(db *gorm.DB, friendshipsRepo domain.FriendshipsRepository, conversationRepo domain.ConversationRepository) *FriendshipUseCase {
	return &FriendshipUseCase{
		db:               db,
		friendshipsRepo:  friendshipsRepo,
		conversationRepo: conversationRepo,
	}
}

func (uc *FriendshipUseCase) AddFriend(userID, friendID uint) error {
	if userID == friendID {
		return errors.New("cannot add self as friend")
	}

	if ok, err := uc.friendshipsRepo.AreFriends(userID, friendID); err != nil {
		return err
	} else if ok {
		return errors.New("users are already friends")
	}

	if ok, err := uc.friendshipsRepo.PendingRequestExists(userID, friendID); err != nil {
		return err
	} else if ok {
		return errors.New("friend request already exists")
	}

	return uc.db.Transaction(func(tx *gorm.DB) error {
		if err := uc.friendshipsRepo.AddFriendTx(tx, userID, friendID); err != nil {
			return err
		}
		return nil
	})
}

func (uc *FriendshipUseCase) GetIncomingRequests(userID uint) ([]domain.FriendshipRequest, error) {
	return uc.friendshipsRepo.IncomingRequests(userID)
}
func (uc *FriendshipUseCase) AcceptFriendRequest(requestID uint) error {
	return uc.db.Transaction(func(tx *gorm.DB) error {
		if err := uc.friendshipsRepo.AcceptFriendRequestTx(tx, requestID); err != nil {
			return err
		}

		// Fetch the friendship request to get userID and friendID
		req, err := uc.friendshipsRepo.GetFriendshipRequestTx(tx, requestID)
		if err != nil {
			return err
		}

		userID := req.ToUserID
		friendID := req.FromUserID

		if ok, err := uc.conversationRepo.ConversationExistsTx(tx, userID, friendID); err != nil {
			return err
		} else if ok {
			return nil // Conversation already exists, no need to create
		}

		_, err = uc.conversationRepo.CreateConversationTx(tx, []uint{userID, friendID})

		return err
	})
}
func (uc *FriendshipUseCase) RejectFriendRequest(requestID uint) error {
	return uc.friendshipsRepo.RejectFriendRequest(requestID)
}
func (uc *FriendshipUseCase) GetFriends(userID uint) ([]domain.User, error) {
	return uc.friendshipsRepo.GetFriends(userID)
}
func (uc *FriendshipUseCase) RemoveFriend(userID, friendID uint) error {
	return uc.friendshipsRepo.RemoveFriend(userID, friendID)
}
