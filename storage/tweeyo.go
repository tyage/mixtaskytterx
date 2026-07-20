package storage

import (
	"errors"
	"sync"
	"time"

	"mixtaskytterx/graph/model"

	"github.com/google/uuid"
)

const tweeyosPerPage = 20

type TweeyoStorage struct {
	tweeyosByID  map[uuid.UUID]*model.Tweeyo
	tweeyos      []*model.Tweeyo // To maintain order
	tweeyoOwners map[uuid.UUID]uuid.UUID // tweeyoID -> userID
	mu           sync.RWMutex
}

func NewTweeyoStorage() *TweeyoStorage {
	return &TweeyoStorage{
		tweeyosByID:  make(map[uuid.UUID]*model.Tweeyo),
		tweeyos:      make([]*model.Tweeyo, 0),
		tweeyoOwners: make(map[uuid.UUID]uuid.UUID),
	}
}

func (s *TweeyoStorage) Create(content string, userID uuid.UUID, isPublic bool) (*model.Tweeyo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := uuid.New()
	tweeyo := &model.Tweeyo{
		ID:        id,
		Content:   content,
		CreatedAt: time.Now().Format(time.RFC3339),
		IsPublic:  isPublic,
	}
	s.tweeyosByID[id] = tweeyo
	s.tweeyos = append(s.tweeyos, tweeyo)
	s.tweeyoOwners[id] = userID
	return tweeyo, nil
}

func paginateTweeyos(tweeyos []*model.Tweeyo, page int) []*model.Tweeyo {
	offset := (page - 1) * tweeyosPerPage
	if offset < 0 {
		offset = 0
	}
	if offset >= len(tweeyos) {
		return []*model.Tweeyo{}
	}

	end := offset + tweeyosPerPage
	if end > len(tweeyos) {
		end = len(tweeyos)
	}

	return tweeyos[offset:end]
}

func (s *TweeyoStorage) GetAll(page int) ([]*model.Tweeyo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return paginateTweeyos(s.tweeyos, page), nil
}

func (s *TweeyoStorage) GetByUserIDPage(targetUserID uuid.UUID, page int) ([]*model.Tweeyo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*model.Tweeyo, 0)
	for _, tweeyo := range s.tweeyos {
		if s.tweeyoOwners[tweeyo.ID] == targetUserID {
			result = append(result, tweeyo)
		}
	}

	return paginateTweeyos(result, page), nil
}

func (s *TweeyoStorage) GetByID(id uuid.UUID) (*model.Tweeyo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tweeyo, ok := s.tweeyosByID[id]
	if !ok {
		return nil, errors.New("tweeyo not found")
	}
	return tweeyo, nil
}

func (s *TweeyoStorage) GetUserIDByTweeyoID(tweeyoID uuid.UUID) (uuid.UUID, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	userID, ok := s.tweeyoOwners[tweeyoID]
	if !ok {
		return uuid.UUID{}, errors.New("tweeyo not found")
	}
	return userID, nil
}

func (s *TweeyoStorage) GetByUserID(targetUserID uuid.UUID) ([]*model.Tweeyo, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*model.Tweeyo, 0)
	for _, tweeyo := range s.tweeyos {
		// Check if tweeyo belongs to target user
		if s.tweeyoOwners[tweeyo.ID] == targetUserID {
			result = append(result, tweeyo)
		}
	}

	return result, nil
}
