package session

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/borgoat/farmfa/api"
)

type inMemSession struct {
	session       api.Session
	encryptedTek  []byte
	encryptedTocs []string
}

// InMemoryStore simply stores session in the process memory.
// If HA or reliability in the event of failure is needed, this is clearly not a great option...
type InMemoryStore struct {
	mu       sync.Mutex
	sessions map[string]*inMemSession
}

func NewInMemoryStore() Store {
	return &InMemoryStore{sessions: map[string]*inMemSession{}}
}

func (i *InMemoryStore) CreateSession(_ context.Context, session *api.Session, encryptedTEK []byte, encryptedTocZero string) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	if _, found := i.sessions[session.Id]; found {
		return ErrSessionAlreadyExists
	}

	i.sessions[session.Id] = &inMemSession{
		session:       *session,
		encryptedTek:  encryptedTEK,
		encryptedTocs: []string{encryptedTocZero},
	}

	return nil
}

func (i *InMemoryStore) GetSession(_ context.Context, id string) (*api.Session, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	s, found := i.sessions[id]
	if !found {
		return nil, ErrSessionNotFound
	}

	session := s.session
	return &session, nil
}

func (i *InMemoryStore) UpdateExpiresAt(_ context.Context, id string, expiresAt time.Time) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	s, found := i.sessions[id]
	if !found {
		return ErrSessionNotFound
	}

	s.session.ExpiresAt = expiresAt
	return nil
}

func (i *InMemoryStore) AddEncryptedToc(_ context.Context, id string, encryptedToc string, _ time.Time) error {
	i.mu.Lock()
	defer i.mu.Unlock()

	s, found := i.sessions[id]
	if !found {
		return ErrSessionNotFound
	}

	if slices.Contains(s.encryptedTocs, encryptedToc) {
		return ErrTocAlreadyExists
	}

	s.encryptedTocs = append(s.encryptedTocs, encryptedToc)
	s.session.TocsProvided += 1

	return nil
}

func (i *InMemoryStore) GetEncryptedTocs(_ context.Context, id string) ([]string, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	s, found := i.sessions[id]
	if !found {
		return nil, ErrSessionNotFound
	}

	return slices.Clone(s.encryptedTocs), nil
}

func (i *InMemoryStore) GetTEK(_ context.Context, id string) ([]byte, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	s, found := i.sessions[id]
	if !found {
		return nil, ErrSessionNotFound
	}

	return s.encryptedTek, nil
}

func (i *InMemoryStore) GarbageCollect(shouldDelete func(session *api.Session) bool) {
	i.mu.Lock()
	defer i.mu.Unlock()

	for id, s := range i.sessions {
		session := s.session
		if shouldDelete(&session) {
			delete(i.sessions, id)
		}
	}
}
