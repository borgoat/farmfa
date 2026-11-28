package cmd

import (
	"errors"
	"fmt"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/borgoat/farmfa/api"
)

func TestWatch(t *testing.T) {
	now := time.Now()
	creds := &api.SessionCredentials{Id: "SESSION", ExpiresAt: now.Add(time.Hour), TocsProvided: 1, TocsThreshold: 2, TocsInGroup: 3, Ttl: 60}
	code := &api.TOTPCode{Totp: "123456", TotpExpiresAt: now.Add(10 * time.Second), SessionExpiresAt: now.Add(time.Minute)}
	generated := 0
	w := newWatch(creds, "TOKEN", nil,
		func() (*api.TOTPCode, error) { generated++; return code, nil },
		func(string) error { return nil },
	)
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}

	// Waiting for Tocs: Enter doesn't start the TTL clock.
	_, cmd := w.Update(enter)
	assert.Nil(t, cmd)
	assert.Contains(t, fmt.Sprint(w.Init()().(tea.BatchMsg)[0]()), "farmfa session join TOKEN")
	assert.Contains(t, w.View().Content, "1 of 2")

	// A failed poll shows the error and polls again.
	_, cmd = w.Update(statusMsg{err: errors.New("oracle unreachable")})
	assert.NotNil(t, cmd)
	assert.Contains(t, w.View().Content, "oracle unreachable")

	// Enough Tocs: stop polling, wait for Enter.
	complete := api.Session{Id: "SESSION", ExpiresAt: now.Add(time.Hour), Complete: true, TocsProvided: 2, TocsThreshold: 2, Ttl: 60}
	_, cmd = w.Update(statusMsg{session: &complete})
	assert.Nil(t, cmd)
	assert.Contains(t, w.View().Content, "Press Enter")
	assert.NotContains(t, w.View().Content, "oracle unreachable")

	_, cmd = w.Update(enter)
	require.NotNil(t, cmd)
	_, _ = w.Update(cmd())
	assert.Contains(t, w.View().Content, "123456")
	assert.Equal(t, 1, generated)

	_, _ = w.Update(copiedMsg(true))
	assert.Contains(t, w.View().Content, "Copied")

	// The TOTP expires: get the next one.
	_, cmd = w.Update(clockMsg(now.Add(11 * time.Second)))
	require.NotNil(t, cmd)
	assert.True(t, w.fetching)

	// The session expires: quit.
	_, cmd = w.Update(clockMsg(now.Add(time.Minute)))
	require.NotNil(t, cmd)
	assert.Equal(t, tea.QuitMsg{}, cmd())
	assert.Contains(t, w.View().Content, "expired")
}
