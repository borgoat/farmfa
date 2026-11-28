package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"filippo.io/age"
	"filippo.io/age/agessh"
	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"
	"golang.org/x/term"
)

// identities reads the --identity file: an age identity file, or an SSH private key.
// The passphrase of an encrypted SSH key is asked on the terminal, only once a Toc needs it.
func identities(cmd *cobra.Command) ([]age.Identity, error) {
	path, err := cmd.Flags().GetString("identity")
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read your identity, set it with --identity: %w", err)
	}

	if !bytes.HasPrefix(bytes.TrimSpace(b), []byte("-----BEGIN")) {
		ids, err := age.ParseIdentities(bytes.NewReader(b))
		if err != nil {
			return nil, fmt.Errorf("failed to parse identity %s: %w", path, err)
		}
		return ids, nil
	}

	id, err := agessh.ParseIdentity(b)
	var missing *ssh.PassphraseMissingError
	if !errors.As(err, &missing) {
		if err != nil {
			return nil, fmt.Errorf("failed to parse SSH key %s: %w", path, err)
		}
		return []age.Identity{id}, nil
	}

	pub := missing.PublicKey
	if pub == nil {
		pubBytes, err := os.ReadFile(path + ".pub")
		if err != nil {
			return nil, fmt.Errorf("the SSH key %s is encrypted, and its public key is needed: %w", path, err)
		}
		if pub, _, _, _, err = ssh.ParseAuthorizedKey(pubBytes); err != nil {
			return nil, fmt.Errorf("failed to parse %s.pub: %w", path, err)
		}
	}
	id, err = agessh.NewEncryptedSSHIdentity(pub, b, func() ([]byte, error) {
		return readPassword(fmt.Sprintf("Passphrase for %s: ", path))
	})
	if err != nil {
		return nil, fmt.Errorf("failed to parse SSH key %s: %w", path, err)
	}
	return []age.Identity{id}, nil
}

// readPassword asks for a password on the terminal, even when standard input is a pipe.
func readPassword(prompt string) ([]byte, error) {
	in, out, err := tea.OpenTTY()
	if err != nil {
		return nil, err
	}
	defer func() { _ = in.Close(); _ = out.Close() }()

	_, _ = fmt.Fprint(out, prompt)
	defer func() { _, _ = fmt.Fprintln(out) }()
	return term.ReadPassword(int(in.Fd()))
}

// isTerminal reports whether v is a file attached to a terminal.
func isTerminal(v any) bool {
	f, ok := v.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}
