// Package emutex provides mutual exclusion for groups of entities.
// A lock is acquired only when all requested entity IDs are simultaneously
// available, and it is held until Unlock is called with the same IDs.
package emutex

import (
	"cmp"
	"sync"
)

// Service is the generic interface for entity-level mutual exclusion.
// T must satisfy cmp.Ordered (e.g. int, string).
type Service[T cmp.Ordered] interface {
	Lock(ids []T)
	Unlock(ids []T)
}

// EntityMutex implements Service. It prevents concurrent access to any
// overlapping set of entity IDs.
type EntityMutex[T cmp.Ordered] struct {
	mux        sync.Mutex
	cond       *sync.Cond
	entityLock map[T]bool
}

// NewService creates a new EntityMutex for entities of type T.
func NewService[T cmp.Ordered]() *EntityMutex[T] {
	em := &EntityMutex[T]{
		entityLock: make(map[T]bool),
	}
	em.cond = sync.NewCond(&em.mux)
	return em
}

// Lock blocks until all ids are simultaneously available, then marks them as
// locked. It is safe to call concurrently from multiple goroutines.
func (s *EntityMutex[T]) Lock(ids []T) {
	s.mux.Lock()
	defer s.mux.Unlock()
	for !s.allAvailable(ids) {
		s.cond.Wait()
	}
	for _, id := range ids {
		s.entityLock[id] = true
	}
}

// Unlock releases all ids and wakes up any goroutines waiting in Lock.
func (s *EntityMutex[T]) Unlock(ids []T) {
	s.mux.Lock()
	for _, id := range ids {
		delete(s.entityLock, id)
	}
	s.mux.Unlock()
	s.cond.Broadcast()
}

// allAvailable reports whether none of the ids is currently locked.
// Must be called with s.mux held.
func (s *EntityMutex[T]) allAvailable(ids []T) bool {
	for _, id := range ids {
		if s.entityLock[id] {
			return false
		}
	}
	return true
}
