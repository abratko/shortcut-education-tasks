package main

import "fmt"

func main() {
	store := NewEventStore()

	id1 := store.Add("user.login", "user: alice")
	store.Add("user.logout", "user: alice")

	if event, ok := store.GetByID(id1); ok {
		fmt.Printf("Event %d: %s - %s at %v\n",
			event.ID, event.Type, event.Data, event.Timestamp)
	}

	fmt.Printf("Total events: %d\n", store.Count())
}
