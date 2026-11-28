package session_test

import (
	"sync"
	"testing"

	"github.com/borgoat/farmfa/api"
	"github.com/borgoat/farmfa/session"
	"github.com/stretchr/testify/assert"
)

func TestMemory_CreateSession(t *testing.T) {
	genericOracleCreateSesssion(t, session.NewInMemoryStore())
}

func TestMemory_AddToc_valid(t *testing.T) {
	genericOracleAddToc_valid(t, session.NewInMemoryStore())
}

func TestMemory_AddToc_empty(t *testing.T) {
	genericOracleAddToc_empty(t, session.NewInMemoryStore())
}

func TestMemory_AddToc_notEncrypted(t *testing.T) {
	genericOracleAddToc_notEncrypted(t, session.NewInMemoryStore())
}

func TestMemory_AddToc_alreadyExists(t *testing.T) {
	genericOracleAddToc_alreadyExists(t, session.NewInMemoryStore())
}

func TestMemory_GenerateTOTP(t *testing.T) {
	genericOracleGenerateTOTP(t, session.NewInMemoryStore())
}

func TestMemory_EndToEnd(t *testing.T) {
	genericOracleEndToEnd(t, session.NewInMemoryStore())
}

func TestMemory_TTL(t *testing.T) {
	genericOracleTTL(t, session.NewInMemoryStore())
}

func TestMemory_Timeout(t *testing.T) {
	genericOracleTimeout(t, session.NewInMemoryStore())
}

func TestMemory_UnknownSession(t *testing.T) {
	genericOracleUnknownSession(t, session.NewInMemoryStore())
}

func TestMemory_GarbageCollect(t *testing.T) {
	store := session.NewInMemoryStore()
	m := session.NewOracle(store)
	creds, err := m.CreateSession(ctx, &api.NewSession{TocZero: dealAndDecrypt(t, 3, 2)[0]})
	assert.NoError(t, err)

	store.GarbageCollect(func(s *api.Session) bool { return s.Id == creds.Id })
	_, err = m.GetSession(ctx, creds.Id)
	assert.ErrorIs(t, err, session.ErrSessionNotFound)
}

// Run with -race: handlers call the store concurrently.
func TestMemory_Concurrent(t *testing.T) {
	m := session.NewOracle(session.NewInMemoryStore())
	toc := dealAndDecrypt(t, 3, 2)[0]
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			creds, err := m.CreateSession(ctx, &api.NewSession{TocZero: toc})
			assert.NoError(t, err)
			_, err = m.GetSession(ctx, creds.Id)
			assert.NoError(t, err)
		}()
	}
	wg.Wait()
}

func TestMemory_FiltersTocs(t *testing.T) {
	genericOracleFiltersTocs(t, session.NewInMemoryStore())
}

func TestMemory_TocsProvided(t *testing.T) {
	genericOracleTocsProvided(t, session.NewInMemoryStore())
}

func TestMemory_WrongKek(t *testing.T) {
	genericOracleWrongKek(t, session.NewInMemoryStore())
}

func TestMemory_RejectsForgedTocs(t *testing.T) {
	genericOracleRejectsForgedTocs(t, session.NewInMemoryStore())
}

func TestMemory_RejectsInvalidTocZero(t *testing.T) {
	genericOracleRejectsInvalidTocZero(t, session.NewInMemoryStore())
}
