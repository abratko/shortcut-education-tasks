package users

import (
	"errors"
	"strings"
	"sync"
)

type UserID = int
type UserDto = map[string]any

type User struct {
	mu    sync.RWMutex
	id   int
	name string
}

var ErrInvalidUserDto = errors.New("invalid user dto")

func NewUser(dto UserDto) (*User, error) {
	id, okID := dto["id"].(int)
	if !okID {
		return nil, ErrInvalidUserDto
	}

	name, okName := dto["name"].(string)
	if !okName || strings.TrimSpace(name) == ""  {
		return nil, ErrInvalidUserDto
	}

	return &User{
		id:   id,
		name: name,
	}, nil
}

func (u *User) ID() int {
	return u.id
}

func (u *User) Name() string {
	u.mu.RLock()
	defer u.mu.RUnlock()

	return u.name
}

func (u *User) SetName(name string) {
	u.mu.Lock()
	defer u.mu.Unlock()

	u.name = name
}
