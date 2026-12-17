package main

import (
	"maps"
	"slices"
	"social-graph/users"
	"sync"
)


type LinkType = string
type Users = map[users.UserID]*users.User 
type UserConections = map[users.UserID]struct{}

type ConRepo = map[users.UserID]UserConections

type TypedConRepo = map[users.UserID]map[LinkType]UserConections

type Graph struct {
	mu sync.RWMutex
	users Users
	cons ConRepo
}

func NewGraph() *Graph {
	
	return &Graph{
		users: Users{},
		cons: ConRepo{},
	}
}

func (g *Graph) AddUser(id int, name string) error {
	user, err := users.NewUser(users.UserDto{
		"id": id,
		"name": name,
	})

	if err != nil {
		return err
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	g.users[user.ID()] = user
	g.cons[user.ID()] = UserConections{}

	return nil
}

func (g *Graph) GetUser(id int) (*users.User, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	user, ok := g.users[id]
	
	if ok {
		return user, true
	}

	return nil, false
}

func (g *Graph) AddConnection(fromID, toID int) bool {
	g.mu.Lock()
	defer g.mu.Unlock()

	if _, ok := g.users[fromID]; !ok {
		return false
	}

	if _, ok := g.users[toID]; !ok {
		return false
	}
	
	g.cons[fromID][toID] = struct{}{}

	return true
}

func (g *Graph) GetConnections(userID int) []*users.User {
	g.mu.RLock()
	defer g.mu.RUnlock()

	userCons, ok := g.cons[userID]
	if !ok {
		return nil
	}

	
	res := make([]*users.User, 0, len(userCons))
	
	for userID := range userCons {
		res = append(res, g.users[userID])
	} 

	return res
}

func (g *Graph) HasConnection(fromID, toID int) bool {
	g.mu.RLock()
	defer g.mu.RUnlock()

	_, ok := g.cons[fromID][toID]

	return ok
}

func (g *Graph) UserCount() int {
	g.mu.RLock()
	defer g.mu.RUnlock()

	return len(g.users)
}

func (g *Graph) RemoveConnection(fromID, toID int) bool {
	g.mu.Lock()
	defer g.mu.Unlock()

	if _, ok := g.cons[fromID][toID]; !ok {
		return false
	}

	delete(g.cons[fromID], toID)
	return true
}

func (g *Graph) RemoveUser(id int) bool {
	g.mu.Lock()
	defer g.mu.Unlock()

	if _, ok := g.users[id]; !ok {
		return false
	}

	delete(g.users, id)
	for friendID := range g.cons[id] {
		delete(g.cons[friendID], id)
	}

	delete(g.cons, id)

	return true
}

func (g *Graph) IsMutual(id1, id2 int) bool {
	g.mu.RLock()
	defer g.mu.RUnlock()

	_, leftOk := g.cons[id1][id2]
	_, rightOk := g.cons[id2][id1]

	return leftOk && rightOk
}

func (g *Graph) ConnectionCount(userID int) int {
	g.mu.RLock()
	defer g.mu.RUnlock()

	return len(g.cons[userID])
}

func (g *Graph) CommonConnections(id1, id2 int) []*users.User {
	g.mu.RLock()
	defer g.mu.RUnlock()

	if len(g.cons[id1]) > len(g.cons[id2]) {
		id1, id2 = id2, id1
	}

	res := make([]*users.User, 0, len(g.cons[id1]))

	for friendID := range g.cons[id1] {
		if _, ok := g.cons[id2][friendID]; ok {
			res = append(res, g.users[friendID])		
		}
	}

	if len(res) == 0 {
		return nil
	}

	return append([]*users.User{}, res...)
}

func (g *Graph) SuggestConnections(userID int) []*users.User {
	// TODO: найти друзей друзей, исключая текущие связи и самого пользователя
	g.mu.RLock()
	defer g.mu.RUnlock()

	res := map[users.UserID]struct{}{}

	for friendID := range g.cons[userID] {
		for friendFriendID := range g.cons[friendID] {
			_, isFriend := g.cons[userID][friendFriendID]
			_, double := res[friendFriendID]

			if !isFriend && friendFriendID != userID && !double {
				res[friendFriendID] = struct{}{}
			}
		} 
	} 

	if len(res) == 0 {
		return nil
	}

	out := make([]*users.User, 0, len(res))
	for id := range res {
		out = append(out, g.users[id]) 
	}

	return out
}

func (g *Graph) GetAllUsers() []*users.User {
	g.mu.RLock()
	defer g.mu.RUnlock()

	return slices.Collect(maps.Values(g.users))
}

type Connection interface {
	Type() string
	Weight() int
}

type Friend struct {
	Since string // Дата начала дружбы
}

func (f Friend) Type() string {
	return "friend"
}

func (f Friend) Weight() int {
	return 10
}

type Follower struct {
	Notifications bool
}

func (f Follower) Type() string {
	return "follower"
}

func (f Follower) Weight() int {
	return 5
}

type Blocked struct {
	Reason string
}

func (b Blocked) Type() string {
	return "blocked"
}

func (b Blocked) Weight() int {
	return -1
}

func (g *Graph) AddTypedConnection(fromID, toID int, conn Connection) bool {
	// TODO
	return false
}

func (g *Graph) GetConnectionsByType(userID int, connType string) []*users.User {
	// TODO
	return nil
}

func (g *Graph) GetConnectionInfo(fromID, toID int) (Connection, bool) {
	// TODO
	return nil, false
}
