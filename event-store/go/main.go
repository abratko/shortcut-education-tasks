package main

import (
	"slices"
	"sync"
	"time"
)

type Event struct {
	ID        int
	Type      string
	Data      string
	Timestamp time.Time
}

type EventStore struct {
	mu sync.RWMutex
	lastID int
	// TODO: добавьте поля
	byID map[int]*Event
	byType map[string][]*Event
}

func NewEventStore() *EventStore {
	return &EventStore{
		byID: make(map[int]*Event),
		byType: make(map[string][]*Event),
	}
}

func (es *EventStore) Add(eventType string, data string) int {
	es.mu.Lock()
	defer es.mu.Unlock()

	event := &Event{
		ID: es.lastID, 
		Type: eventType,
		Data: data,
		Timestamp: time.Now(),
	}
	es.lastID++
	es.byID[event.ID] = event

	if _, ok := es.byType[event.Type]; !ok {
		es.byType[event.Type] = []*Event{}
	}

	es.byType[event.Type] = append(es.byType[event.Type], event)
	
	return event.ID
}

func (es *EventStore) GetAll() []Event {
	es.mu.RLock()
	defer es.mu.RUnlock()

	all := make([]Event, len(es.byID))

	for _, ptrEvent := range es.byID {
		all = append(all, *ptrEvent)
	}

	return all
}

func (es *EventStore) GetByID(id int) (Event, bool) {
	es.mu.RLock()
	defer es.mu.RUnlock()

	ptrEvent, ok := es.byID[id]

	return *ptrEvent, ok
}

func (es *EventStore) Count() int {
	es.mu.RLock()
	defer es.mu.RUnlock()
	
	return len(es.byID)
}

func (es *EventStore) GetByType(eventType string) []Event {
	es.mu.RLock()
	defer es.mu.RUnlock()
	

	byType, ok := es.byType[eventType]
	if !ok {
		return nil
	}

	res := make([]Event, len(byType))
	for _, ptrEvent := range byType {
		res = append(res, *ptrEvent)
	} 

	return res
}

func (es *EventStore) FindAfter(timestamp time.Time) []Event {
	return es.Filter(func(e Event) bool {
		return e.Timestamp.After(timestamp) 
	})
}

func (es *EventStore) GetRange(startID, endID int) []Event {
	return es.Filter(func(e Event) bool {
		return e.ID >= startID && e.ID <= endID 
	})
}

func (es *EventStore) Filter(predicate func(Event) bool) []Event {
	es.mu.RLock()
	defer es.mu.RUnlock()

	res := make([]Event, 0, len(es.byID))

	for _, ptrEvent := range es.byID {
		
		if !predicate(*ptrEvent) {
			continue
		}

		res = append(res, *ptrEvent)
	}

	if len(res) == 0 {
		return nil
	} 

	return slices.Clip(res)
}
