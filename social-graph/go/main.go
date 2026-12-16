package main

import (
	"maps"
	"slices"
)

type User struct {
	ID   int
	Name string
}

type LinkType = string
type UserId = int
type Users = map[UserId]*User 
type UserConections = map[UserId]struct{}

type ConRepo = map[UserId]UserConections

type TypedConRepo = map[UserId]map[LinkType]UserConections

type Graph struct {
	users Users
	cons ConRepo
}

func NewGraph() *Graph {
	
	return &Graph{
		users: Users{},
		cons: ConRepo{},
	}
}

func (g *Graph) AddUser(id int, name string) {
	
	user := User{
		ID: id, 
		Name: name,
	}

	g.users[user.ID] = &user
	g.cons[user.ID] = UserConections{}
}

func (g *Graph) GetUser(id int) (*User, bool) {
	user, ok := g.users[id]
	
	if ok {
		return user, true
	}

	return nil, false
}

func (g *Graph) AddConnection(fromID, toID int) bool {
	// TODO: вернуть false если один из пользователей не существует
	if _, ok := g.users[fromID]; !ok {
		return false
	}

	if _, ok := g.users[toID]; !ok {
		return false
	}
	
	g.cons[fromID][toID] = struct{}{}

	return true
}

func (g *Graph) GetConnections(userID int) []*User {
	userCons, ok := g.cons[userID]
	if !ok {
		return nil
	}

	
	res := make([]*User, len(userCons))
	
	for userID := range userCons {
		res = append(res, g.users[userID])
	} 

	return res
}

func (g *Graph) HasConnection(fromID, toID int) bool {
	_, ok := g.cons[fromID][toID]

	return ok
}

func (g *Graph) UserCount() int {
	return len(g.users)
}

func (g *Graph) RemoveConnection(fromID, toID int) bool {
	if _, ok := g.cons[fromID][toID]; !ok {
		return false
	}

	delete(g.cons[fromID], toID)
	return true
}

func (g *Graph) RemoveUser(id int) bool {
	if _, ok := g.users[id]; !ok {
		return false
	}

	delete(g.users, id)
	for friendID := range g.cons[id] {
		delete(g.cons[friendID], id)
	}

	delete(g.cons, id)

	return false
}

func (g *Graph) IsMutual(id1, id2 int) bool {
	_, leftOk := g.cons[id1][id2]
	_, rightOk := g.cons[id2][id1]

	return leftOk && rightOk
}

func (g *Graph) ConnectionCount(userID int) int {
	return len(g.cons[userID])
}

func (g *Graph) CommonConnections(id1, id2 int) []*User {
	if len(g.cons[id1]) > len(g.cons[id2]) {
		id1, id2 = id2, id1
	}

	res := make([]*User, 0, len(g.cons[id1]))

	for friendID := range g.cons[id1] {
		if _, ok := g.cons[id2][friendID]; ok {
			res = append(res, g.users[friendID])		
		}
	}

	if len(res) == 0 {
		return nil
	}

	return slices.Clip(res)
}

func (g *Graph) SuggestConnections(userID int) []*User {
	// TODO: найти друзей друзей, исключая текущие связи и самого пользователя
	res := map[UserId]struct{}{}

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

	out := make([]*User, len(res))
	i := 0
	for id := range res {
		out[i] = g.users[id] 
		i++
	}

	return out
}

func (g *Graph) GetAllUsers() []*User {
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

func (g *Graph) GetConnectionsByType(userID int, connType string) []*User {
	// TODO
	return nil
}

func (g *Graph) GetConnectionInfo(fromID, toID int) (Connection, bool) {
	// TODO
	return nil, false
}
