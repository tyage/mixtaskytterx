package graph

import (
	"mixtaskytterx/storage"

	"github.com/google/uuid"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct {
	Storage        *storage.TweeyoStorage
	UserStorage    *storage.UserStorage
	TimelineUserID uuid.UUID
}
