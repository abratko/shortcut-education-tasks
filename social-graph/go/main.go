package main

import (
	"maps"
	"slices"
	"social-graph/users"
	"sync"
)


type LinkType = string
type Users = map[users.UserID]*users.User 
type UntypedConnection = struct{}

type UserConections = map[users.UserID]any

type ConnRepo = map[users.UserID]UserConections

type Connection interface {
	Type() string
	Weight() int
}

type Graph struct {
	mu sync.RWMutex
	users Users
	connsOut ConnRepo
	connsIn ConnRepo
}

func NewGraph() *Graph {
	
	return &Graph{
		users: Users{},
		connsOut: ConnRepo{},
		connsIn: ConnRepo{},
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
	g.connsOut[user.ID()] = UserConections{}
	g.connsIn[user.ID()] = UserConections{}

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

func (g *Graph) connectUsers(fromID, toID int, conType any) bool {
	g.mu.Lock()
	defer g.mu.Unlock()

	if _, ok := g.users[fromID]; !ok {
		return false
	}

	if _, ok := g.users[toID]; !ok {
		return false
	}
	
	g.connsOut[fromID][toID] = conType
	g.connsIn[toID][fromID] = conType

	return true
}

func (g *Graph) AddConnection(fromID, toID int) bool {
	return g.connectUsers(fromID, toID, struct{}{})
}

func (g *Graph) GetConnections(userID int) []*users.User {
	g.mu.RLock()
	defer g.mu.RUnlock()

	userCons, ok := g.connsOut[userID]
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

	_, ok := g.connsOut[fromID][toID]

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

	if _, ok := g.connsOut[fromID][toID]; !ok {
		return false
	}

	delete(g.connsOut[fromID], toID)
	delete(g.connsIn[toID], fromID)
	return true
}

func (g *Graph) RemoveUser(id int) bool {
	g.mu.Lock()
	defer g.mu.Unlock()

	if _, ok := g.users[id]; !ok {
		return false
	}

	delete(g.users, id)
	for toID := range g.connsOut[id] {
		delete(g.connsIn[toID], id)
	}

	for fromID := range g.connsIn[id] {
		delete(g.connsOut[fromID], id)
	}

	delete(g.connsOut, id)
	delete(g.connsIn, id)

	return true
}

func (g *Graph) IsMutual(id1, id2 int) bool {
	g.mu.RLock()
	defer g.mu.RUnlock()

	_, outOk := g.connsOut[id1][id2]
	_, inOk := g.connsOut[id2][id1]

	return outOk && inOk
}

func (g *Graph) ConnectionCount(userID int) int {
	g.mu.RLock()
	defer g.mu.RUnlock()

	return len(g.connsOut[userID])
}

func (g *Graph) CommonConnections(id1, id2 int) []*users.User {
	g.mu.RLock()
	defer g.mu.RUnlock()

	if len(g.connsOut[id1]) > len(g.connsOut[id2]) {
		id1, id2 = id2, id1
	}

	res := make([]*users.User, 0, len(g.connsOut[id1]))

	for friendID := range g.connsOut[id1] {
		if _, ok := g.connsOut[id2][friendID]; ok {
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

	for friendID := range g.connsOut[userID] {
		for friendFriendID := range g.connsOut[friendID] {
			_, isFriend := g.connsOut[userID][friendFriendID]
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

func (g *Graph) AddTypedConnection(fromID, toID int, conn Connection) bool {
	return g.connectUsers(fromID, toID, conn)
}

func (g *Graph) GetConnectionsByType(userID int, connType string) []*users.User {
	g.mu.RLock()
	defer g.mu.RUnlock()

	if _, ok := g.connsOut[userID]; !ok {
		return nil
	}

	res := make([]*users.User, 0, len(g.connsOut[userID]))

	for toID := range g.connsOut[userID] {
		_, okToEmpty := g.connsOut[userID][toID].(struct{})
		
		if okToEmpty && connType == "" {
			res = append(res, g.users[toID])

			continue
		} 

		conn, okToInface := g.connsOut[userID][toID].(Connection)
		
		if !okToInface ||  conn.Type() != connType {
			continue
		}

		res = append(res, g.users[toID])
	}

	if len(res) == 0 {
		return nil
	}

	return append([]*users.User{}, res...)
}

func (g *Graph) GetConnectionInfo(fromID, toID int) (Connection, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	conn, ok := g.connsOut[fromID][toID].(Connection)
	if !ok {
		return nil, false
	}

	return conn, true
}
