package session_test

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"filippo.io/age"
	"filippo.io/age/armor"
	"github.com/borgoat/farmfa/api"
	"github.com/borgoat/farmfa/deal"
	"github.com/borgoat/farmfa/session"
	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testSecret = "HXDMVJECJJWSRB3HWIZR4IFUGFTMXBOZ"

var ctx = context.Background()

// dealAndDecrypt deals testSecret to n players with threshold k, and returns their decrypted Tocs.
func dealAndDecrypt(t *testing.T, n, k int) []api.Toc {
	t.Helper()
	ids := make([]*age.X25519Identity, n)
	players := make([]*deal.Player, n)
	for i := range ids {
		var err error
		ids[i], err = age.GenerateX25519Identity()
		require.NoError(t, err)
		players[i], err = deal.NewPlayer(fmt.Sprintf("p%d", i), deal.EncryptWithAge(ids[i].Recipient()))
		require.NoError(t, err)
	}
	enc, err := deal.CreateTocs("test", testSecret, players, k)
	require.NoError(t, err)

	tocs := make([]api.Toc, n)
	for i := range ids {
		r, err := age.Decrypt(armor.NewReader(strings.NewReader(enc[fmt.Sprintf("p%d", i)])), ids[i])
		require.NoError(t, err)
		require.NoError(t, json.NewDecoder(r).Decode(&tocs[i]))
	}
	return tocs
}

// sealFor encrypts a Toc with a session's TEK, as a constituent would.
func sealFor(t *testing.T, tek string, toc api.Toc) string {
	t.Helper()
	r, err := age.ParseX25519Recipient(tek)
	require.NoError(t, err)
	var out bytes.Buffer
	aw := armor.NewWriter(&out)
	w, err := age.Encrypt(aw, r)
	require.NoError(t, err)
	require.NoError(t, json.NewEncoder(w).Encode(toc))
	require.NoError(t, w.Close())
	require.NoError(t, aw.Close())
	return out.String()
}

func kekOf(creds *api.SessionCredentials) *api.SessionKeyEncryptionKey {
	return &api.SessionKeyEncryptionKey{Kek: creds.Kek}
}

func genericOracleCreateSesssion(t *testing.T, store session.Store) {
	m := session.NewOracle(store)
	creds, err := m.CreateSession(ctx, &api.NewSession{TocZero: api.Toc{
		GroupId:        "TTXAIGO4",
		GroupSize:      20,
		GroupThreshold: 10,
		Note:           nil,
		Share:          []byte{0x33, 0x5D, 0x58, 0x8C, 0x29, 0x7A, 0x81, 0x43, 0x5D, 0x9B, 0x8E, 0x50, 0xC3, 0xEF, 0xB0, 0x7D, 0x62, 0xE5, 0xA7, 0xD8, 0xA3, 0x12, 0x85, 0x59, 0x8C, 0xE4, 0x7, 0xA9, 0x4F, 0x20, 0xD3, 0xB8, 0x12},
		TocId:          []byte{0x26, 0x7, 0x2B, 0x5, 0xF3, 0x7D, 0x10, 0x38, 0x44},
	}})
	assert.NoError(t, err)
	assert.Equal(t, false, creds.Complete)

	// assert that TEK is a valid age recipient
	_, err = age.ParseX25519Recipient(creds.Tek)
	assert.NoError(t, err)
}

func genericOracleAddToc_valid(t *testing.T, store session.Store) {
	m := session.NewOracle(store)
	creds, err := m.CreateSession(ctx, &api.NewSession{TocZero: api.Toc{
		GroupId:        "ZUX44STM",
		GroupSize:      20,
		GroupThreshold: 10,
		Note:           nil,
		Share:          []byte{0x90, 0x8D, 0xA3, 0xC6, 0xB0, 0x9A, 0xEE, 0x7E, 0x85, 0xA3, 0xB3, 0xE, 0x19, 0xEE, 0x25, 0x28, 0xD9, 0x37, 0x25, 0xA7, 0xB2, 0xBE, 0x65, 0xF6, 0xAD, 0x5B, 0xED, 0xD5, 0x9B, 0x69, 0xF9, 0xC6, 0xA},
		TocId:          []byte{0xB4, 0xF, 0x68, 0x1B, 0x5D, 0xB8, 0x42, 0x87, 0x6D},
	}})
	assert.NoError(t, err)

	err = m.AddToc(ctx, creds.Id, "-----BEGIN AGE ENCRYPTED FILE-----\nYWdlLWVuY3J5cHRpb24ub3JnL3YxCi0+IFgyNTUxOSBaSXR1aVIyTFFoUjFTMS9q\nRDBPTm05V3JxV3Rvc2tqdGFaYXdEQ3ZZeVhzCjRLRE96OVFkNFE3WUVpMUxmdCth\nTlpJbVFLaCtteDhMZ0pVVU5wanI2L3MKLS0tIFdiSXlrSGFSdTdDb2pRenJCN3dW\ndXVNN3hhTWJLdm05Vy9WRlF6cHdDdzgKlaMq9Aiaz98nHMzmGoRoyjU+DxxR3tVh\n/B981Y+P2ZHIaS9Dzr4pR2SbX/Y/SdTdYkACvET3uXNvVAtFMgETQcQwan2sEkty\nVmb82mem0r9/WyWQ6N1psebsEkicOo2LGJkcDgeNlSWmRPrT830NRim4LLqVkWpe\npqaUdRcIu0H4eP4yAdHwXAyUtuualkLZuax/t7D4W5mzu+UOdqYkOqvh84wpX9Ml\nQ2CzgL+KACOmE/lMh5qGxfydnxw0z19p\n-----END AGE ENCRYPTED FILE-----\n")
	assert.NoError(t, err)
}

func genericOracleAddToc_empty(t *testing.T, store session.Store) {
	m := session.NewOracle(store)
	creds, err := m.CreateSession(ctx, &api.NewSession{TocZero: api.Toc{
		GroupId:        "ZUX44STM",
		GroupSize:      20,
		GroupThreshold: 10,
		Note:           nil,
		Share:          []byte{0x90, 0x8D, 0xA3, 0xC6, 0xB0, 0x9A, 0xEE, 0x7E, 0x85, 0xA3, 0xB3, 0xE, 0x19, 0xEE, 0x25, 0x28, 0xD9, 0x37, 0x25, 0xA7, 0xB2, 0xBE, 0x65, 0xF6, 0xAD, 0x5B, 0xED, 0xD5, 0x9B, 0x69, 0xF9, 0xC6, 0xA},
		TocId:          []byte{0xB4, 0xF, 0x68, 0x1B, 0x5D, 0xB8, 0x42, 0x87, 0x6D},
	}})
	assert.NoError(t, err)

	err = m.AddToc(ctx, creds.Id, "")
	assert.ErrorIs(t, err, session.ErrEmptyToc)
}

func genericOracleAddToc_notEncrypted(t *testing.T, store session.Store) {
	m := session.NewOracle(store)
	creds, err := m.CreateSession(ctx, &api.NewSession{TocZero: api.Toc{
		GroupId:        "ZUX44STM",
		GroupSize:      20,
		GroupThreshold: 10,
		Note:           nil,
		Share:          []byte{0x90, 0x8D, 0xA3, 0xC6, 0xB0, 0x9A, 0xEE, 0x7E, 0x85, 0xA3, 0xB3, 0xE, 0x19, 0xEE, 0x25, 0x28, 0xD9, 0x37, 0x25, 0xA7, 0xB2, 0xBE, 0x65, 0xF6, 0xAD, 0x5B, 0xED, 0xD5, 0x9B, 0x69, 0xF9, 0xC6, 0xA},
		TocId:          []byte{0xB4, 0xF, 0x68, 0x1B, 0x5D, 0xB8, 0x42, 0x87, 0x6D},
	}})
	assert.NoError(t, err)

	err = m.AddToc(ctx, creds.Id, "this is not an age armored string")
	assert.ErrorIs(t, err, session.ErrTocIsNotEncrypted)
}

func genericOracleAddToc_alreadyExists(t *testing.T, store session.Store) {
	m := session.NewOracle(store)
	creds, err := m.CreateSession(ctx, &api.NewSession{TocZero: api.Toc{
		GroupId:        "ZUX44STM",
		GroupSize:      20,
		GroupThreshold: 10,
		Note:           nil,
		Share:          []byte{0x90, 0x8D, 0xA3, 0xC6, 0xB0, 0x9A, 0xEE, 0x7E, 0x85, 0xA3, 0xB3, 0xE, 0x19, 0xEE, 0x25, 0x28, 0xD9, 0x37, 0x25, 0xA7, 0xB2, 0xBE, 0x65, 0xF6, 0xAD, 0x5B, 0xED, 0xD5, 0x9B, 0x69, 0xF9, 0xC6, 0xA},
		TocId:          []byte{0xB4, 0xF, 0x68, 0x1B, 0x5D, 0xB8, 0x42, 0x87, 0x6D},
	}})
	assert.NoError(t, err)

	err = m.AddToc(ctx, creds.Id, "-----BEGIN AGE ENCRYPTED FILE-----\nYWdlLWVuY3J5cHRpb24ub3JnL3YxCi0+IFgyNTUxOSBaSXR1aVIyTFFoUjFTMS9q\nRDBPTm05V3JxV3Rvc2tqdGFaYXdEQ3ZZeVhzCjRLRE96OVFkNFE3WUVpMUxmdCth\nTlpJbVFLaCtteDhMZ0pVVU5wanI2L3MKLS0tIFdiSXlrSGFSdTdDb2pRenJCN3dW\ndXVNN3hhTWJLdm05Vy9WRlF6cHdDdzgKlaMq9Aiaz98nHMzmGoRoyjU+DxxR3tVh\n/B981Y+P2ZHIaS9Dzr4pR2SbX/Y/SdTdYkACvET3uXNvVAtFMgETQcQwan2sEkty\nVmb82mem0r9/WyWQ6N1psebsEkicOo2LGJkcDgeNlSWmRPrT830NRim4LLqVkWpe\npqaUdRcIu0H4eP4yAdHwXAyUtuualkLZuax/t7D4W5mzu+UOdqYkOqvh84wpX9Ml\nQ2CzgL+KACOmE/lMh5qGxfydnxw0z19p\n-----END AGE ENCRYPTED FILE-----\n")
	assert.NoError(t, err)

	err = m.AddToc(ctx, creds.Id, "-----BEGIN AGE ENCRYPTED FILE-----\nYWdlLWVuY3J5cHRpb24ub3JnL3YxCi0+IFgyNTUxOSBaSXR1aVIyTFFoUjFTMS9q\nRDBPTm05V3JxV3Rvc2tqdGFaYXdEQ3ZZeVhzCjRLRE96OVFkNFE3WUVpMUxmdCth\nTlpJbVFLaCtteDhMZ0pVVU5wanI2L3MKLS0tIFdiSXlrSGFSdTdDb2pRenJCN3dW\ndXVNN3hhTWJLdm05Vy9WRlF6cHdDdzgKlaMq9Aiaz98nHMzmGoRoyjU+DxxR3tVh\n/B981Y+P2ZHIaS9Dzr4pR2SbX/Y/SdTdYkACvET3uXNvVAtFMgETQcQwan2sEkty\nVmb82mem0r9/WyWQ6N1psebsEkicOo2LGJkcDgeNlSWmRPrT830NRim4LLqVkWpe\npqaUdRcIu0H4eP4yAdHwXAyUtuualkLZuax/t7D4W5mzu+UOdqYkOqvh84wpX9Ml\nQ2CzgL+KACOmE/lMh5qGxfydnxw0z19p\n-----END AGE ENCRYPTED FILE-----\n")
	assert.ErrorIs(t, err, session.ErrTocAlreadyExists)
}

func genericOracleGenerateTOTP(t *testing.T, store session.Store) {
	m := session.NewOracle(store)
	creds, err := m.CreateSession(ctx, &api.NewSession{TocZero: api.Toc{
		GroupId:        "3OROTSEU",
		GroupSize:      5,
		GroupThreshold: 2,
		Note:           nil,
		Share:          []byte{0x71, 0x26, 0x3, 0x97, 0xFD, 0x6F, 0x8C, 0x44, 0x4A, 0x61, 0x40, 0x16, 0xEE, 0x3E, 0x24, 0x66, 0x9F, 0x12, 0xE, 0x98, 0x67, 0x94, 0x6D, 0xDF, 0x38, 0x4C, 0x3, 0x6, 0x7C, 0xE8, 0xC9, 0xBF, 0xA0},
		TocId:          []byte{0xB0, 0x9F, 0x1C, 0x9B, 0x3F, 0x4B, 0xA2, 0xC3, 0x9B},
	}})
	assert.NoError(t, err)

	tek, err := age.ParseX25519Recipient(creds.Tek)
	assert.NoError(t, err)

	var out bytes.Buffer
	aw := armor.NewWriter(&out)
	w, err := age.Encrypt(aw, tek)
	assert.NoError(t, err)
	jEnc := json.NewEncoder(w)

	err = jEnc.Encode(&api.Toc{
		GroupId:        "3OROTSEU",
		GroupSize:      5,
		GroupThreshold: 2,
		Note:           nil,
		Share:          []byte{0x95, 0xC5, 0x4, 0xD2, 0x67, 0xFB, 0x85, 0x58, 0x4A, 0xCD, 0x1C, 0x19, 0x28, 0xD5, 0x78, 0xDE, 0x92, 0x65, 0x45, 0x9D, 0x30, 0xCD, 0xC1, 0xC1, 0xDF, 0x64, 0x44, 0x31, 0xEC, 0x76, 0xE7, 0x6, 0x16},
		TocId:          []byte{0xB0, 0x9F, 0x1C, 0x9B, 0x3F, 0x4B, 0xA2, 0xC3, 0x9B},
	})
	assert.NoError(t, err)

	assert.NoError(t, w.Close())
	assert.NoError(t, aw.Close())

	err = m.AddToc(ctx, creds.Id, out.String())
	assert.NoError(t, err)

	key := &api.SessionKeyEncryptionKey{Kek: creds.Kek}

	code, err := m.GenerateTOTP(ctx, creds.Id, key)
	assert.NoError(t, err)
	assert.Regexp(t, regexp.MustCompile(`^\d{6}$`), code.Totp)
}

func genericOracleEndToEnd(t *testing.T, store session.Store) {
	tocs := dealAndDecrypt(t, 3, 2)
	m := session.NewOracle(store)

	creds, err := m.CreateSession(ctx, &api.NewSession{TocZero: tocs[0]})
	require.NoError(t, err)
	require.NoError(t, m.AddToc(ctx, creds.Id, sealFor(t, creds.Tek, tocs[2])))

	code, err := m.GenerateTOTP(ctx, creds.Id, kekOf(creds))
	require.NoError(t, err)
	want, err := totp.GenerateCode(testSecret, time.Now())
	require.NoError(t, err)
	assert.Equal(t, want, code.Totp)
	assert.True(t, code.TotpExpiresAt.After(time.Now()))
}

func genericOracleTTL(t *testing.T, store session.Store) {
	tocs := dealAndDecrypt(t, 3, 2)
	now := time.Now()
	m := session.NewOracle(store)
	session.SetClock(m, func() time.Time { return now })

	ttl := 120
	creds, err := m.CreateSession(ctx, &api.NewSession{TocZero: tocs[0], Ttl: &ttl})
	require.NoError(t, err)
	assert.WithinDuration(t, now.Add(session.SessionTimeout), creds.ExpiresAt, time.Second)
	require.NoError(t, m.AddToc(ctx, creds.Id, sealFor(t, creds.Tek, tocs[1])))

	code, err := m.GenerateTOTP(ctx, creds.Id, kekOf(creds))
	require.NoError(t, err)
	end := now.Add(time.Duration(ttl) * time.Second)
	assert.WithinDuration(t, end, code.SessionExpiresAt, time.Second)

	// Later TOTPs within the ttl work, but don't extend it
	now = now.Add(time.Duration(ttl-1) * time.Second)
	code, err = m.GenerateTOTP(ctx, creds.Id, kekOf(creds))
	require.NoError(t, err)
	assert.WithinDuration(t, end, code.SessionExpiresAt, time.Second)

	now = now.Add(2 * time.Second)
	_, err = m.GenerateTOTP(ctx, creds.Id, kekOf(creds))
	assert.ErrorIs(t, err, session.ErrSessionExpired)
	_, err = m.GetSession(ctx, creds.Id)
	assert.ErrorIs(t, err, session.ErrSessionExpired)
}

func genericOracleTimeout(t *testing.T, store session.Store) {
	tocs := dealAndDecrypt(t, 3, 2)
	now := time.Now()
	m := session.NewOracle(store)
	session.SetClock(m, func() time.Time { return now })

	creds, err := m.CreateSession(ctx, &api.NewSession{TocZero: tocs[0]})
	require.NoError(t, err)

	now = now.Add(session.SessionTimeout)
	assert.ErrorIs(t, m.AddToc(ctx, creds.Id, sealFor(t, creds.Tek, tocs[1])), session.ErrSessionExpired)
	_, err = m.GenerateTOTP(ctx, creds.Id, kekOf(creds))
	assert.ErrorIs(t, err, session.ErrSessionExpired)
}

func genericOracleUnknownSession(t *testing.T, store session.Store) {
	assert.ErrorIs(t, store.AddEncryptedToc(ctx, "does-not-exist", "toc", time.Now().Add(time.Hour)), session.ErrSessionNotFound)

	m := session.NewOracle(store)
	_, err := m.GetSession(ctx, "does-not-exist")
	assert.ErrorIs(t, err, session.ErrSessionNotFound)
	_, err = m.GenerateTOTP(ctx, "does-not-exist", &api.SessionKeyEncryptionKey{Kek: []byte("x")})
	assert.ErrorIs(t, err, session.ErrSessionNotFound)
}

// Tocs that are replayed, from another group, or not Tocs at all must not count towards the threshold.
func genericOracleFiltersTocs(t *testing.T, store session.Store) {
	tocs := dealAndDecrypt(t, 3, 2)
	foreign := dealAndDecrypt(t, 3, 2)
	m := session.NewOracle(store)

	creds, err := m.CreateSession(ctx, &api.NewSession{TocZero: tocs[0]})
	require.NoError(t, err)

	require.NoError(t, m.AddToc(ctx, creds.Id, sealFor(t, creds.Tek, tocs[0])))
	require.NoError(t, m.AddToc(ctx, creds.Id, sealFor(t, creds.Tek, foreign[1])))
	r, err := age.ParseX25519Recipient(creds.Tek)
	require.NoError(t, err)
	var junk bytes.Buffer
	aw := armor.NewWriter(&junk)
	w, err := age.Encrypt(aw, r)
	require.NoError(t, err)
	_, _ = w.Write([]byte("not a toc"))
	require.NoError(t, w.Close())
	require.NoError(t, aw.Close())
	require.NoError(t, m.AddToc(ctx, creds.Id, junk.String()))

	_, err = m.GenerateTOTP(ctx, creds.Id, kekOf(creds))
	assert.ErrorIs(t, err, session.ErrNotEnoughTocs)

	require.NoError(t, m.AddToc(ctx, creds.Id, sealFor(t, creds.Tek, tocs[1])))
	code, err := m.GenerateTOTP(ctx, creds.Id, kekOf(creds))
	require.NoError(t, err)
	want, err := totp.GenerateCode(testSecret, time.Now())
	require.NoError(t, err)
	assert.Equal(t, want, code.Totp)
}

func genericOracleTocsProvided(t *testing.T, store session.Store) {
	tocs := dealAndDecrypt(t, 3, 2)
	m := session.NewOracle(store)

	creds, err := m.CreateSession(ctx, &api.NewSession{TocZero: tocs[0]})
	require.NoError(t, err)
	assert.False(t, creds.Complete)

	require.NoError(t, m.AddToc(ctx, creds.Id, sealFor(t, creds.Tek, tocs[1])))
	s, err := m.GetSession(ctx, creds.Id)
	require.NoError(t, err)
	assert.Equal(t, 2, s.TocsProvided)
	assert.True(t, s.Complete)
}

func genericOracleWrongKek(t *testing.T, store session.Store) {
	tocs := dealAndDecrypt(t, 3, 2)
	m := session.NewOracle(store)

	creds, err := m.CreateSession(ctx, &api.NewSession{TocZero: tocs[0]})
	require.NoError(t, err)
	require.NoError(t, m.AddToc(ctx, creds.Id, sealFor(t, creds.Tek, tocs[1])))

	for _, kek := range [][]byte{[]byte("short"), bytes.Repeat([]byte{0x42}, len(creds.Kek))} {
		_, err = m.GenerateTOTP(ctx, creds.Id, &api.SessionKeyEncryptionKey{Kek: kek})
		assert.ErrorIs(t, err, session.ErrInvalidKek)
	}
}

// forge returns a copy of toc with a corrupted share, keeping its Shamir x-coordinate (the last byte).
func forge(toc api.Toc) api.Toc {
	toc.Share = bytes.Clone(toc.Share)
	toc.Share[0] ^= 1
	return toc
}

// Forged Tocs must not count, nor take the place of the genuine Toc with the same x-coordinate.
func genericOracleRejectsForgedTocs(t *testing.T, store session.Store) {
	tocs := dealAndDecrypt(t, 3, 2)
	m := session.NewOracle(store)

	creds, err := m.CreateSession(ctx, &api.NewSession{TocZero: tocs[0]})
	require.NoError(t, err)
	require.NotNil(t, creds.TocGroupKey)

	unsigned := forge(tocs[1])
	unsigned.Signature = nil

	keyless := forge(tocs[1])
	keyless.GroupKey, keyless.Signature = nil, nil

	_, attackerKey, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)
	otherKey := forge(tocs[1])
	deal.SignToc(&otherKey, attackerKey)

	for _, forged := range []api.Toc{unsigned, keyless, otherKey, forge(tocs[2])} {
		require.NoError(t, m.AddToc(ctx, creds.Id, sealFor(t, creds.Tek, forged)))
	}
	_, err = m.GenerateTOTP(ctx, creds.Id, kekOf(creds))
	assert.ErrorIs(t, err, session.ErrNotEnoughTocs)

	require.NoError(t, m.AddToc(ctx, creds.Id, sealFor(t, creds.Tek, tocs[2])))
	code, err := m.GenerateTOTP(ctx, creds.Id, kekOf(creds))
	require.NoError(t, err)
	want, err := totp.GenerateCode(testSecret, time.Now())
	require.NoError(t, err)
	assert.Equal(t, want, code.Totp)
}

func genericOracleRejectsInvalidTocZero(t *testing.T, store session.Store) {
	tocs := dealAndDecrypt(t, 3, 2)
	m := session.NewOracle(store)

	tampered := tocs[0]
	tampered.GroupThreshold = 3
	empty := tocs[0]
	empty.GroupKey = &[]byte{}
	unsigned := tocs[0]
	unsigned.Signature = nil

	for _, toc := range []api.Toc{tampered, empty, unsigned} {
		_, err := m.CreateSession(ctx, &api.NewSession{TocZero: toc})
		assert.ErrorIs(t, err, session.ErrInvalidTocSignature)
	}
}
