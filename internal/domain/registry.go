package domain

import (
	"sync"
	"time"
)

// RoomRegistry manages the lifecycle of rooms keyed by room number. A future
// persistent implementation can replace the in-memory one behind this
// interface.
type RoomRegistry interface {
	// GetOrCreate returns the room for the number, creating it (with the given
	// password) if it does not exist. The created bool reports whether this
	// call created the room.
	GetOrCreate(number, password string) (room *Room, created bool)
	// Get returns the room for the number, or nil if it does not exist.
	Get(number string) *Room
	// Remove deletes the room for the number.
	Remove(number string)
	// Count returns the number of active rooms.
	Count() int
	// OccupantCount returns the total number of occupants across all rooms.
	OccupantCount() int
}

// MemRegistry is an in-memory RoomRegistry guarded by a mutex.
type MemRegistry struct {
	mu    sync.Mutex
	rooms map[string]*Room
	now   func() time.Time
}

// NewMemRegistry creates an empty in-memory registry.
func NewMemRegistry(now func() time.Time) *MemRegistry {
	if now == nil {
		now = time.Now
	}
	return &MemRegistry{
		rooms: make(map[string]*Room),
		now:   now,
	}
}

// GetOrCreate implements RoomRegistry.
func (m *MemRegistry) GetOrCreate(number, password string) (*Room, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r, ok := m.rooms[number]; ok {
		return r, false
	}
	r := NewRoom(number, password, m.now)
	m.rooms[number] = r
	return r, true
}

// Get implements RoomRegistry.
func (m *MemRegistry) Get(number string) *Room {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.rooms[number]
}

// Remove implements RoomRegistry.
func (m *MemRegistry) Remove(number string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.rooms, number)
}

// Count implements RoomRegistry.
func (m *MemRegistry) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.rooms)
}

// OccupantCount implements RoomRegistry.
func (m *MemRegistry) OccupantCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	total := 0
	for _, r := range m.rooms {
		total += len(r.occupants)
	}
	return total
}
