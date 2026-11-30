package graph

import "mixtaskytterx/storage"

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require
// here.

type Resolver struct{
	Storage     *storage.TweeyoStorage
	UserStorage *storage.UserStorage
}
