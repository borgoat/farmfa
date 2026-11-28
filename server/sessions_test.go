package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/borgoat/farmfa/api"
	"github.com/borgoat/farmfa/server"
	"github.com/borgoat/farmfa/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	createSessionBody = `
{
	"toc_zero": {
		"group_id": "7GCUCI2Y",
		"group_size": 5,
		"group_threshold": 2,
		"share": "C2iCgb3pRfxPJw2a7od8p4ShkhrDWAm/Dt6ioQNAVFPZ",
		"toc_id": "5oaAUX9b6aBE"
	}
}
`
)

func newHandler(t *testing.T) http.Handler {
	t.Helper()
	h, err := server.Handler(session.NewOracle(session.NewInMemoryStore()))
	require.NoError(t, err)
	return h
}

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) api.ErrorCode {
	t.Helper()
	var e api.Error
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &e))
	return e.Code
}

func TestCreateSession(t *testing.T) {
	rec := do(t, newHandler(t), http.MethodPost, "/sessions", createSessionBody)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestGetSession_notFound(t *testing.T) {
	rec := do(t, newHandler(t), http.MethodGet, "/sessions/nope", "")
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.Equal(t, api.SessionNotFound, errorCode(t, rec))
}

func TestGenerateTotp_notEnoughTocs(t *testing.T) {
	h := newHandler(t)
	rec := do(t, h, http.MethodPost, "/sessions", createSessionBody)
	require.Equal(t, http.StatusOK, rec.Code)
	var creds api.SessionCredentials
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &creds))

	body, err := json.Marshal(api.SessionKeyEncryptionKey{Kek: creds.Kek})
	require.NoError(t, err)
	rec = do(t, h, http.MethodPost, "/sessions/"+creds.Id+"/totp", string(body))
	assert.Equal(t, http.StatusConflict, rec.Code)
	assert.Equal(t, api.NotEnoughTocs, errorCode(t, rec))
}

func TestPostToc_notEncrypted(t *testing.T) {
	h := newHandler(t)
	rec := do(t, h, http.MethodPost, "/sessions", createSessionBody)
	require.Equal(t, http.StatusOK, rec.Code)
	var creds api.SessionCredentials
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &creds))

	rec = do(t, h, http.MethodPost, "/sessions/"+creds.Id+"/tocs", `{"encrypted_toc":"plain text"}`)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, api.InvalidToc, errorCode(t, rec))
}

func TestCreateSession_invalidRequest(t *testing.T) {
	rec := do(t, newHandler(t), http.MethodPost, "/sessions", `{"toc_zero": {"group_id": "x"}}`)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, api.InvalidRequest, errorCode(t, rec))
}

func TestCreateSession_bodyTooLarge(t *testing.T) {
	body := `{"toc_zero": {"note": "` + strings.Repeat("x", 128<<10) + `"}}`
	rec := do(t, newHandler(t), http.MethodPost, "/sessions", body)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, api.InvalidRequest, errorCode(t, rec))
}

func TestCreateSession_invalidSignature(t *testing.T) {
	body := strings.Replace(createSessionBody, `"toc_id"`, `"group_key": "", "toc_id"`, 1)
	rec := do(t, newHandler(t), http.MethodPost, "/sessions", body)
	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, api.InvalidToc, errorCode(t, rec))
}
