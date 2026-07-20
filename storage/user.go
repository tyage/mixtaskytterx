package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"regexp"
	"sync"
	"unicode/utf8"

	"mixtaskytterx/graph/model"

	"github.com/google/uuid"
)

const (
	MinUsernameLength = 8
	MinPasswordLength = 8
)

type UserStorage struct {
	users        map[uuid.UUID]*model.User
	usersByName  map[string]*model.User
	passwords    map[uuid.UUID]string // userID -> hashed password
	usersByToken map[string]*model.User // token -> user
	mu           sync.RWMutex
}

func NewUserStorage() *UserStorage {
	return &UserStorage{
		users:        make(map[uuid.UUID]*model.User),
		usersByName:  make(map[string]*model.User),
		passwords:    make(map[uuid.UUID]string),
		usersByToken: make(map[string]*model.User),
	}
}

func (s *UserStorage) hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

func (s *UserStorage) Register(username, password string) (*model.User, error) {
	return s.register(username, password, true)
}

// RegisterSystemUser registers a seeded service account without applying the
// public username length requirement.
func (s *UserStorage) RegisterSystemUser(username, password string) (*model.User, error) {
	return s.register(username, password, false)
}

func (s *UserStorage) register(username, password string, enforceUsernameLength bool) (*model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if enforceUsernameLength && len(username) < MinUsernameLength {
		return nil, errors.New("username must be at least 8 characters long")
	}

	// Validate username: only a-z and 0-9
	matched, _ := regexp.MatchString("^[a-z0-9]+$", username)
	if !matched {
		return nil, errors.New("username must contain only lowercase letters (a-z) and numbers (0-9)")
	}

	if utf8.RuneCountInString(password) < MinPasswordLength {
		return nil, errors.New("password must be at least 8 characters long")
	}

	if _, exists := s.usersByName[username]; exists {
		return nil, errors.New("username already exists")
	}

	id := uuid.New()
	token := uuid.New().String()
	user := &model.User{
		ID:       id,
		Username: username,
		Token:    token,
	}

	s.users[id] = user
	s.usersByName[username] = user
	s.passwords[id] = s.hashPassword(password)
	s.usersByToken[token] = user

	return user, nil
}

func (s *UserStorage) Login(username, password string) (*model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.usersByName[username]
	if !exists {
		return nil, errors.New("invalid credentials")
	}

	hashedPassword := s.hashPassword(password)
	if s.passwords[user.ID] != hashedPassword {
		return nil, errors.New("invalid credentials")
	}

	return user, nil
}

func (s *UserStorage) GetByID(id uuid.UUID) (*model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.users[id]
	if !ok {
		return nil, errors.New("user not found")
	}
	return user, nil
}

func (s *UserStorage) GetUserIDByToken(token string) (uuid.UUID, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.usersByToken[token]
	if !ok {
		return uuid.UUID{}, errors.New("invalid token")
	}
	return user.ID, nil
}

func (s *UserStorage) GetByUsername(username string) (*model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.usersByName[username]
	if !ok {
		return nil, errors.New("user not found")
	}
	return user, nil
}
