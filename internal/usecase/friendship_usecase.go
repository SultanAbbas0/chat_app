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

	return uc.db.Transaction(func(tx *gorm.DB) error {
		if err := uc.friendshipsRepo.AddFriendTx(tx, userID, friendID); err != nil {
			return err
		}
		_, err := uc.conversationRepo.CreateConversationTx(tx, []uint{userID, friendID})
		return err
	})
}
