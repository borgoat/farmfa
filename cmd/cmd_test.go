package cmd

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"filippo.io/age"
	"filippo.io/age/armor"
	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/borgoat/farmfa/api"
	"github.com/borgoat/farmfa/server"
	"github.com/borgoat/farmfa/session"
)

const testSecret = "HXDMVJECJJWSRB3HWIZR4IFUGFTMXBOZ"

func run(t *testing.T, stdin string, args ...string) string {
	t.Helper()
	c := rootCmd()
	var out bytes.Buffer
	c.SetArgs(args)
	c.SetIn(strings.NewReader(stdin))
	c.SetOut(&out)
	c.SetErr(io.Discard)
	require.NoError(t, c.Execute(), "farmfa %v", args)
	return out.String()
}

func decrypt(t *testing.T, id *age.X25519Identity, armored string) string {
	t.Helper()
	r, err := age.Decrypt(armor.NewReader(strings.NewReader(armored)), id)
	require.NoError(t, err)
	b, err := io.ReadAll(r)
	require.NoError(t, err)
	return string(b)
}

// TestSession walks the README: deal, start a session, join it, and generate the TOTP.
func TestSession(t *testing.T) {
	handler, err := server.Handler(session.NewOracle(session.NewInMemoryStore()))
	require.NoError(t, err)
	srv := httptest.NewServer(handler)
	defer srv.Close()

	t.Setenv("FARMFA_ADDRESS", srv.URL)
	t.Setenv("FARMFA_THRESHOLD", "2")

	ids := map[string]*age.X25519Identity{}
	args := []string{"dealer"}
	for _, name := range []string{"alice", "bob", "carol"} {
		id, err := age.GenerateX25519Identity()
		require.NoError(t, err)
		ids[name] = id
		args = append(args, "-p", name+"="+id.Recipient().String())
	}

	var tocs map[string]string
	require.NoError(t, json.Unmarshal([]byte(run(t, testSecret+"\n", args...)), &tocs))
	require.Len(t, tocs, 3)

	var creds api.SessionCredentials
	require.NoError(t, json.Unmarshal([]byte(run(t, decrypt(t, ids["alice"], tocs["alice"]), "session", "start")), &creds))

	assert.Contains(t, run(t, decrypt(t, ids["carol"], tocs["carol"]), "session", "join", creds.Id, creds.Tek), creds.Id)

	var status api.Session
	require.NoError(t, json.Unmarshal([]byte(run(t, "", "session", "status", creds.Id)), &status))
	assert.Equal(t, 2, status.TocsProvided)
	assert.True(t, status.Complete)

	credsJSON, err := json.Marshal(creds)
	require.NoError(t, err)
	var code api.TOTPCode
	require.NoError(t, json.Unmarshal([]byte(run(t, string(credsJSON), "session", "totp")), &code))
	want, err := totp.GenerateCode(testSecret, time.Now())
	require.NoError(t, err)
	assert.Equal(t, want, code.Totp)
}

func TestSession_apiError(t *testing.T) {
	handler, err := server.Handler(session.NewOracle(session.NewInMemoryStore()))
	require.NoError(t, err)
	srv := httptest.NewServer(handler)
	defer srv.Close()

	c := rootCmd()
	c.SetArgs([]string{"session", "status", "nope", "-a", srv.URL})
	c.SetOut(io.Discard)
	c.SetErr(io.Discard)
	assert.ErrorContains(t, c.Execute(), "SessionNotFound")
}
