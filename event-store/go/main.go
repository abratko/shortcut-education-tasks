package main

import "time"

type Event struct {
	ID        int
	Type      string
	Data      string
	Timestamp time.Time
}

type EventStore struct {
	// TODO: добавьте поля
}

func NewEventStore() *EventStore {
	// TODO
	return nil
}

func (es *EventStore) Add(eventType string, data string) int {
	// TODO: создать событие, добавить в хранилище, вернуть ID
	return 0
}

func (es *EventStore) GetAll() []Event {
	// TODO: вернуть копию всех событий
	return nil
}

func (es *EventStore) GetByID(id int) (Event, bool) {
	// TODO: найти событие по ID
	return Event{}, false
}

func (es *EventStore) Count() int {
	// TODO: получить количество событий
	return 0
}

func (es *EventStore) GetByType(eventType string) []Event {
	// TODO
	return nil
}

func (es *EventStore) FindAfter(timestamp time.Time) []Event {
	// TODO
	return nil
}

func (es *EventStore) GetRange(startID, endID int) []Event {
	// TODO: включая startID и endID
	return nil
}

func (es *EventStore) Filter(predicate func(Event) bool) []Event {
	// TODO: вернуть события, для которых predicate вернул true
	return nil
}
