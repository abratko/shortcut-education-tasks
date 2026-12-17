package users

import (
	"errors"
	"sync"
)

type UserID = int
type UserDto = map[string]any

type User struct {
	mu    sync.RWMutex
	_id   int
	_name string
}

var ErrInvalidUserDto = errors.New("invalid user dto")

func NewUser(dto UserDto) (*User, error) {
	id, okID := dto["id"].(int)
	name, okName := dto["name"].(string)

	if !okID && !okName {
		return nil, ErrInvalidUserDto
	}

	return &User{
		_id:   id,
		_name: name,
	}, nil
}

func (u *User) ID() int {
	return u._id
}

func (u *User) Name() string {
	u.mu.RLock()
	defer u.mu.RUnlock()

	return u._name
}

func (u *User) SetName(name string) {
	u.mu.Lock()
	defer u.mu.Unlock()

	u._name = name
}
