package main

type User struct {
	ID   int
	Name string
}

type Graph struct {
	// TODO: добавьте поля для хранения пользователей и связей
}

func NewGraph() *Graph {
	// TODO
	return nil
}

func (g *Graph) AddUser(id int, name string) {
	// TODO
}

func (g *Graph) GetUser(id int) (*User, bool) {
	// TODO
	return nil, false
}

func (g *Graph) AddConnection(fromID, toID int) bool {
	// TODO: вернуть false если один из пользователей не существует
	return false
}

func (g *Graph) GetConnections(userID int) []*User {
	// TODO: вернуть слайс указателей на пользователей
	return nil
}

func (g *Graph) HasConnection(fromID, toID int) bool {
	// TODO
	return false
}

func (g *Graph) UserCount() int {
	return 0
}

func (g *Graph) RemoveConnection(fromID, toID int) bool {
	// TODO: вернуть true если связь была удалена
	return false
}

func (g *Graph) RemoveUser(id int) bool {
	// TODO: удалить пользователя и все его связи
	return false
}

func (g *Graph) IsMutual(id1, id2 int) bool {
	// TODO: проверить связь в обе стороны
	return false
}

func (g *Graph) ConnectionCount(userID int) int {
	// TODO
	return 0
}

func (g *Graph) CommonConnections(id1, id2 int) []*User {
	// TODO: найти пользователей, с которыми связаны оба
	return nil
}

func (g *Graph) SuggestConnections(userID int) []*User {
	// TODO: найти друзей друзей, исключая текущие связи и самого пользователя
	return nil
}

func (g *Graph) GetAllUsers() []*User {
	// TODO
	return nil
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
