package session

import (
	"context"
	"errors"
	"time"

	"github.com/borgoat/farmfa/api"
)

// Store is used to keep track of Sessions, and their Tocs
// ErrSessionNotFound may be returned by any method where a session is referenced by ID.
// ctx carries the request's deadline to stores that do I/O.
type Store interface {
	// CreateSession is used to persist a new session.
	// It may return ErrSessionAlreadyExists if the ID in session has been already used
	CreateSession(ctx context.Context, session *api.Session, encryptedTEK []byte, encryptedTocZero string) error

	// GetSession retrieves a session by its ID.
	// ErrSessionNotFound may be returned if the provided ID does not exist.
	GetSession(ctx context.Context, id string) (*api.Session, error)

	// UpdateExpiresAt changes when the session expires.
	UpdateExpiresAt(ctx context.Context, id string, expiresAt time.Time) error

	// AddEncryptedToc is used to append a Toc to an existing session.
	// It may return ErrTocAlreadyExists if the provided value has already been seen
	// ErrSessionNotFound may also be returned.
	// expiresAt lets stores with native expiry (e.g. DynamoDB TTL) drop the Toc along with its session.
	AddEncryptedToc(ctx context.Context, id string, encryptedToc string, expiresAt time.Time) error

	// GetEncryptedTocs returns a slice of strings with the encrypted Tocs
	GetEncryptedTocs(ctx context.Context, id string) ([]string, error)

	// GetTEK is used to retrieve the Toc encryption key
	GetTEK(ctx context.Context, id string) ([]byte, error)

	// GarbageCollect should process all sessions by sending them to the shouldDelete func;
	// if it returns true, remove the given session from storage
	GarbageCollect(shouldDelete func(session *api.Session) bool)
}

var ErrSessionNotFound = errors.New("session not found")
var ErrSessionAlreadyExists = errors.New("a session with the requested ID already exists")
var ErrTocAlreadyExists = errors.New("the provided Toc already exists")
