package storage

import (
	"errors"
	"graphql-memo-server/graph/model"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type MemoStorage struct {
	memoMap  map[uuid.UUID]*model.Memo
	memos    []*model.Memo                  // To maintain order
	userIDs  map[uuid.UUID]uuid.UUID        // memoID -> userID
	readBy   map[uuid.UUID]map[uuid.UUID]bool // memoID -> userID -> isRead
	mu       sync.RWMutex
}

func NewMemoStorage() *MemoStorage {
	return &MemoStorage{
		memoMap: make(map[uuid.UUID]*model.Memo),
		memos:   make([]*model.Memo, 0),
		userIDs: make(map[uuid.UUID]uuid.UUID),
		readBy:  make(map[uuid.UUID]map[uuid.UUID]bool),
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
	s.memoMap[id] = memo
	s.memos = append(s.memos, memo)
	s.userIDs[id] = userID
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

	memo, ok := s.memoMap[id]
	if !ok {
		return nil, errors.New("memo not found")
	}
	return memo, nil
}

func (s *MemoStorage) GetUserIDByMemoID(memoID uuid.UUID) (uuid.UUID, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	userID, ok := s.userIDs[memoID]
	if !ok {
		return uuid.UUID{}, errors.New("memo not found")
	}
	return userID, nil
}

func (s *MemoStorage) MarkAsRead(memoID uuid.UUID, userID uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.memoMap[memoID]; !ok {
		return errors.New("memo not found")
	}

	if s.readBy[memoID] == nil {
		s.readBy[memoID] = make(map[uuid.UUID]bool)
	}
	s.readBy[memoID][userID] = true
	return nil
}

func (s *MemoStorage) IsReadBy(memoID uuid.UUID, userID uuid.UUID) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.readBy[memoID] == nil {
		return false
	}
	return s.readBy[memoID][userID]
}

func (s *MemoStorage) SearchByUserAndKeyword(targetUserID uuid.UUID, keyword string) ([]*model.Memo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*model.Memo, 0)
	for _, memo := range s.memos {
		// Check if memo belongs to target user
		if s.userIDs[memo.ID] != targetUserID {
			continue
		}

		// Search keyword in content (case-sensitive)
		if keyword != "" {
			if !strings.Contains(memo.Content, keyword) {
				continue
			}
		}

		result = append(result, memo)
	}

	return result, nil
}

func (s *MemoStorage) ResetAllRead(userID uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Remove all read marks for this user
	for memoID := range s.readBy {
		if s.readBy[memoID] != nil {
			delete(s.readBy[memoID], userID)
		}
	}

	return nil
}

