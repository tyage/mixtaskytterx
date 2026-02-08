package storage

import (
	"errors"
	"graphql-memo-server/graph/model"
	"sync"
	"time"

	"github.com/google/uuid"
)

type MemoStorage struct {
	memosByID  map[uuid.UUID]*model.Memo
	memos      []*model.Memo           // To maintain order
	memoOwners map[uuid.UUID]uuid.UUID // memoID -> userID
	mu      sync.RWMutex
}

func NewMemoStorage() *MemoStorage {
	return &MemoStorage{
		memosByID:  make(map[uuid.UUID]*model.Memo),
		memos:      make([]*model.Memo, 0),
		memoOwners: make(map[uuid.UUID]uuid.UUID),
	}
}

func (s *MemoStorage) Create(content string, userID uuid.UUID, isPublic bool) (*model.Memo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := uuid.New()
	memo := &model.Memo{
		ID:        id,
		Content:   content,
		CreatedAt: time.Now().Format(time.RFC3339),
		IsPublic:  isPublic,
	}
	s.memosByID[id] = memo
	s.memos = append(s.memos, memo)
	s.memoOwners[id] = userID
	return memo, nil
}

func (s *MemoStorage) GetAll(page int) ([]*model.Memo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Pagination: 20 items per page
	limit := 20
	offset := (page - 1) * limit

	if offset < 0 {
		offset = 0
	}

	if offset >= len(s.memos) {
		return []*model.Memo{}, nil
	}

	end := offset + limit
	if end > len(s.memos) {
		end = len(s.memos)
	}

	return s.memos[offset:end], nil
}

func (s *MemoStorage) GetByID(id uuid.UUID) (*model.Memo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	memo, ok := s.memosByID[id]
	if !ok {
		return nil, errors.New("memo not found")
	}
	return memo, nil
}

func (s *MemoStorage) GetUserIDByMemoID(memoID uuid.UUID) (uuid.UUID, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	userID, ok := s.memoOwners[memoID]
	if !ok {
		return uuid.UUID{}, errors.New("memo not found")
	}
	return userID, nil
}

func (s *MemoStorage) GetByUserID(targetUserID uuid.UUID) ([]*model.Memo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*model.Memo, 0)
	for _, memo := range s.memos {
		// Check if memo belongs to target user
		if s.memoOwners[memo.ID] == targetUserID {
			result = append(result, memo)
		}
	}

	return result, nil
}

