package cmd

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"filippo.io/age"
	"filippo.io/age/armor"
	"github.com/pquerna/otp/totp"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/ssh"

	"github.com/borgoat/farmfa/api"
	"github.com/borgoat/farmfa/deal"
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

	token, err := joinToken(srv.URL, creds.Id, creds.Tek)
	require.NoError(t, err)
	assert.Contains(t, run(t, decrypt(t, ids["carol"], tocs["carol"]), "session", "join", token), creds.Id)
	// The older form, before join tokens.
	assert.Contains(t, run(t, decrypt(t, ids["bob"], tocs["bob"]), "session", "join", creds.Id, creds.Tek), creds.Id)

	var status api.Session
	require.NoError(t, json.Unmarshal([]byte(run(t, "", "session", "status", token)), &status))
	assert.Equal(t, 3, status.TocsProvided)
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

// TestSession_sshKeys deals to SSH and GitHub keys, imports a Toc, and joins with encrypted Tocs.
func TestSession_sshKeys(t *testing.T) {
	handler, err := server.Handler(session.NewOracle(session.NewInMemoryStore()))
	require.NoError(t, err)
	srv := httptest.NewServer(handler)
	defer srv.Close()

	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))
	t.Setenv("FARMFA_ADDRESS", srv.URL)
	t.Setenv("FARMFA_THRESHOLD", "2")

	alice, aliceKey := sshKey(t, dir, "alice")
	bob, bobKey := sshKey(t, dir, "bob")
	keys := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/bob.keys", r.URL.Path)
		_, _ = io.WriteString(w, "ecdsa-sha2-nistp256 AAAAE2VjZHNhLXNoYTItbmlzdHAyNTYAAAAIbmlzdHAyNTYAAABBBEmKSENjQEezOmxkZMy7opKgwFB9nkt5YRrYMjNuG5N87uRgg6CLrbo5wAdT/y6v0mKV0U2w0WZ2YB/++Tpockg=\n")
		_, _ = w.Write(bob)
	}))
	defer keys.Close()
	githubKeysURL = keys.URL + "/%s.keys"
	defer func() { githubKeysURL = "https://github.com/%s.keys" }()

	carol, err := age.GenerateX25519Identity()
	require.NoError(t, err)
	carolKey := filepath.Join(dir, "carol.txt")
	require.NoError(t, os.WriteFile(carolKey, []byte(carol.String()+"\n"), 0o600))

	dealt := run(t, testSecret+"\n", "dealer",
		"-p", "alice="+strings.TrimSpace(string(alice)),
		"-p", "bob=github:bob",
		"-p", "carol="+carol.Recipient().String(),
	)
	tocsFile := filepath.Join(dir, "tocs.json")
	require.NoError(t, os.WriteFile(tocsFile, []byte(dealt), 0o600))
	var tocs map[string]string
	require.NoError(t, json.Unmarshal([]byte(dealt), &tocs))

	// Bob imports his Toc from the whole output of the dealer, twice.
	assert.Contains(t, run(t, "", "toc", "import", tocsFile, "-i", bobKey), "Imported")
	assert.Contains(t, run(t, "", "toc", "import", tocsFile, "-i", bobKey), "Imported")
	tocsDir, err := tocsDir()
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(tocsDir, dir))
	stored, err := filepath.Glob(filepath.Join(tocsDir, "*.age"))
	require.NoError(t, err)
	require.Len(t, stored, 1)
	info, err := os.Stat(stored[0])
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	// Alice starts with her encrypted Toc on standard input, Carol joins with hers in a file.
	var creds api.SessionCredentials
	require.NoError(t, json.Unmarshal([]byte(run(t, tocs["alice"], "session", "start", "-i", aliceKey)), &creds))
	token, err := joinToken(srv.URL, creds.Id, creds.Tek)
	require.NoError(t, err)
	carolToc := filepath.Join(dir, "carol.age")
	require.NoError(t, os.WriteFile(carolToc, []byte(tocs["carol"]), 0o600))
	run(t, "", "session", "join", token, carolToc, "-i", carolKey)

	// Bob's imported Toc is the one of the session's group.
	c := &cobra.Command{}
	c.Flags().String("identity", bobKey, "")
	toc, err := importedToc(c, creds.TocGroupId)
	require.NoError(t, err)
	assert.Equal(t, creds.TocGroupId, toc.GroupId)
	_, err = importedToc(c, "NOTIMPORTED")
	assert.ErrorContains(t, err, "haven't imported")
}

func TestToc_importTampered(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))

	id, err := age.GenerateX25519Identity()
	require.NoError(t, err)
	key := filepath.Join(dir, "key.txt")
	require.NoError(t, os.WriteFile(key, []byte(id.String()+"\n"), 0o600))

	var tocs map[string]string
	require.NoError(t, json.Unmarshal([]byte(run(t, testSecret+"\n", "dealer", "-t", "2", "-p", "a="+id.Recipient().String(), "-p", "b="+id.Recipient().String())), &tocs))
	var toc api.Toc
	require.NoError(t, json.Unmarshal([]byte(decrypt(t, id, tocs["a"])), &toc))
	note := "tampered"
	toc.Note = &note
	tampered, err := deal.EncryptWithAge(id.Recipient())(&toc)
	require.NoError(t, err)

	c := rootCmd()
	c.SetArgs([]string{"toc", "import", "-i", key})
	c.SetIn(strings.NewReader(tampered))
	c.SetOut(io.Discard)
	c.SetErr(io.Discard)
	assert.ErrorContains(t, c.Execute(), "signature")
}

func TestSession_joinOtherOracle(t *testing.T) {
	token, err := joinToken("https://evil.example.com", "SESSION", "age1tek")
	require.NoError(t, err)

	c := rootCmd()
	c.SetArgs([]string{"session", "join", token, "-a", "https://oracle.example.com"})
	c.SetIn(strings.NewReader("{}"))
	c.SetOut(io.Discard)
	c.SetErr(io.Discard)
	assert.ErrorContains(t, c.Execute(), "--address https://evil.example.com")
}

func TestTocPath(t *testing.T) {
	_, err := tocPath("../../etc/passwd")
	assert.Error(t, err)
	_, err = tocPath("I5QROLFXIB7PQGLNWSQSYLCZ6M")
	assert.NoError(t, err)
}

// sshKey writes an unencrypted ed25519 SSH key to dir, and returns its public key and path.
func sshKey(t *testing.T, dir, name string) ([]byte, string) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)
	block, err := ssh.MarshalPrivateKey(priv, name)
	require.NoError(t, err)
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, pem.EncodeToMemory(block), 0o600))
	sshPub, err := ssh.NewPublicKey(pub)
	require.NoError(t, err)
	return ssh.MarshalAuthorizedKey(sshPub), path
}
