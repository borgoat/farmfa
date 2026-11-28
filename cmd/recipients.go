package cmd

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"filippo.io/age"
	"filippo.io/age/agessh"
	"golang.org/x/crypto/ssh"
)

// githubKeysURL lists the SSH keys of a GitHub user, a variable so tests can serve their own.
var githubKeysURL = "https://github.com/%s.keys"

// parseRecipients reads a player's key: an age public key, an SSH public key,
// or github:<user> for the SSH keys of a GitHub user. It logs the keys it fetches to log.
func parseRecipients(ctx context.Context, key string, log io.Writer) ([]age.Recipient, error) {
	switch {
	case strings.HasPrefix(key, "github:"):
		return githubRecipients(ctx, strings.TrimPrefix(key, "github:"), log)
	case strings.HasPrefix(key, "ssh-"):
		r, err := agessh.ParseRecipient(key)
		if err != nil {
			return nil, err
		}
		return []age.Recipient{r}, nil
	default:
		return age.ParseRecipients(strings.NewReader(key))
	}
}

// githubRecipients fetches the SSH keys of a GitHub user, skipping the types age can't encrypt to.
func githubRecipients(ctx context.Context, user string, log io.Writer) ([]age.Recipient, error) {
	src := fmt.Sprintf(githubKeysURL, url.PathEscape(user))
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch %s: %s", src, resp.Status)
	}

	var recipients []age.Recipient
	s := bufio.NewScanner(io.LimitReader(resp.Body, 1<<20))
	for s.Scan() {
		pub, _, _, _, err := ssh.ParseAuthorizedKey(s.Bytes())
		if err != nil {
			continue
		}
		r, err := agessh.ParseRecipient(string(ssh.MarshalAuthorizedKey(pub)))
		if err != nil {
			continue
		}
		recipients = append(recipients, r)
		_, _ = fmt.Fprintf(log, "github:%s: %s %s\n", user, pub.Type(), ssh.FingerprintSHA256(pub))
	}
	if err := s.Err(); err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", src, err)
	}
	if len(recipients) == 0 {
		return nil, fmt.Errorf("%s has no ssh-ed25519 or ssh-rsa key", src)
	}
	return recipients, nil
}
