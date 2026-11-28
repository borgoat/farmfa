package cmd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"charm.land/huh/v2"
	"filippo.io/age"
	"filippo.io/age/armor"
	"github.com/spf13/cobra"

	"github.com/borgoat/farmfa/api"
	"github.com/borgoat/farmfa/deal"
)

func tocCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "toc",
		Short: "Keep your Tocs, ready for sessions",
	}
	c.AddCommand(tocImportCmd())
	return c
}

func tocImportCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "import [file]",
		Short: "Import your Toc from the dealer",
		Long: `Import your Toc from the dealer's output, read from file or standard input:
the JSON object mapping each player to their Toc, or only your encrypted Toc.

The Toc that --identity decrypts is checked, then kept, still encrypted, in your config directory.
"session start" and "session join" use it when you don't pass a Toc.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			b, err := readInput(cmd, args)
			if err != nil {
				return err
			}
			toc, encrypted, err := dealtToc(cmd, b)
			if err != nil {
				return err
			}

			// The group key comes with the Toc, so this catches corruption, not a forgery of the whole Toc.
			switch {
			case toc.Signature == nil:
				_, _ = fmt.Fprintln(cmd.ErrOrStderr(), "Warning: this Toc isn't signed, so a forged Toc could break your sessions. Ask the dealer to deal again with a recent farMFA.")
			case toc.GroupKey == nil || !deal.VerifyToc(toc, *toc.GroupKey):
				return errors.New("this Toc doesn't match its signature: it was corrupted or tampered with")
			}

			path, err := tocPath(toc.GroupId)
			if err != nil {
				return err
			}
			if old, err := os.ReadFile(path); err == nil && !bytes.Equal(old, encrypted) {
				return fmt.Errorf("you already imported another Toc of group %s, in %s", toc.GroupId, path)
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				return err
			}
			if err := os.WriteFile(path, encrypted, 0o600); err != nil {
				return err
			}

			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Imported %s\nto %s\n", describeToc(toc), path)
			return err
		},
	}
}

// readToc reads the Toc in the file named in args, or on standard input: a Toc, or the dealer's output,
// decrypted with --identity. When neither is given, it uses the Toc imported for group,
// or asks which imported Toc to use when group is empty.
func readToc(cmd *cobra.Command, args []string, group string) (*api.Toc, error) {
	if len(args) == 0 && isTerminal(cmd.InOrStdin()) {
		return importedToc(cmd, group)
	}

	b, err := readInput(cmd, args)
	if err != nil {
		return nil, err
	}
	if !isEncrypted(b) {
		var toc api.Toc
		if err := json.Unmarshal(b, &toc); err != nil {
			return nil, fmt.Errorf("failed to decode Toc: %w", err)
		}
		if toc.GroupId != "" {
			return &toc, nil
		}
	}
	toc, _, err := dealtToc(cmd, b)
	return toc, err
}

// dealtToc finds the Toc that --identity decrypts in b: the dealer's JSON object mapping each player
// to their Toc, or one encrypted Toc. It returns the Toc, and its encrypted form.
func dealtToc(cmd *cobra.Command, b []byte) (*api.Toc, []byte, error) {
	candidates := [][]byte{b}
	var dealt map[string]string
	if json.Unmarshal(b, &dealt) == nil {
		candidates = candidates[:0]
		for _, encrypted := range dealt {
			candidates = append(candidates, []byte(encrypted))
		}
	}

	ids, err := identities(cmd)
	if err != nil {
		return nil, nil, err
	}
	for _, c := range candidates {
		if !isEncrypted(c) {
			continue
		}
		toc, err := decryptToc(c, ids)
		var noMatch *age.NoIdentityMatchError
		if errors.As(err, &noMatch) {
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		return toc, c, nil
	}
	return nil, nil, errors.New("found no Toc encrypted for your identity: set it with --identity")
}

// importedToc decrypts the Toc imported for group, or lets the player pick one of their imported Tocs.
func importedToc(cmd *cobra.Command, group string) (*api.Toc, error) {
	var paths []string
	if group != "" {
		path, err := tocPath(group)
		if err != nil {
			return nil, err
		}
		if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("you haven't imported a Toc of group %s: pass your Toc as a file or on standard input", group)
		}
		paths = []string{path}
	} else {
		dir, err := tocsDir()
		if err != nil {
			return nil, err
		}
		if paths, err = filepath.Glob(filepath.Join(dir, "*.age")); err != nil {
			return nil, err
		}
		if len(paths) == 0 {
			return nil, errors.New(`no Toc: pass it as a file or on standard input, or import it with "farmfa toc import"`)
		}
	}

	ids, err := identities(cmd)
	if err != nil {
		return nil, err
	}
	options := make([]huh.Option[*api.Toc], 0, len(paths))
	for _, path := range paths {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		toc, err := decryptToc(b, ids)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt %s: %w", path, err)
		}
		options = append(options, huh.NewOption(describeToc(toc), toc))
	}
	if len(options) == 1 {
		return options[0].Value, nil
	}
	slices.SortFunc(options, func(a, b huh.Option[*api.Toc]) int { return strings.Compare(a.Key, b.Key) })

	var toc *api.Toc
	err = huh.NewSelect[*api.Toc]().Title("Which Toc?").Options(options...).Value(&toc).Run()
	return toc, err
}

// tocsDir is where "toc import" keeps Tocs, still encrypted for their player.
func tocsDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "farmfa", "tocs"), nil
}

// groupIDPattern matches the group IDs the dealer makes with rand.Text.
var groupIDPattern = regexp.MustCompile(`^[A-Z2-7]+$`)

// tocPath is the file of the imported Toc of a group.
func tocPath(group string) (string, error) {
	// The group ID comes from the dealer: it must not escape the directory.
	if !groupIDPattern.MatchString(group) {
		return "", fmt.Errorf("invalid Toc group ID %q", group)
	}
	dir, err := tocsDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, group+".age"), nil
}

func describeToc(toc *api.Toc) string {
	note := "Toc"
	if toc.Note != nil && *toc.Note != "" {
		note = *toc.Note
	}
	return fmt.Sprintf("%s (group %s, %d of %d needed)", note, toc.GroupId, toc.GroupThreshold, toc.GroupSize)
}

// isEncrypted reports whether b is an age file, armored or not.
func isEncrypted(b []byte) bool {
	b = bytes.TrimSpace(b)
	return bytes.HasPrefix(b, []byte(armor.Header)) || bytes.HasPrefix(b, []byte("age-encryption.org/"))
}

func decryptToc(b []byte, ids []age.Identity) (*api.Toc, error) {
	var r io.Reader = bytes.NewReader(b)
	if b := bytes.TrimSpace(b); bytes.HasPrefix(b, []byte(armor.Header)) {
		r = armor.NewReader(bytes.NewReader(b))
	}
	d, err := age.Decrypt(r, ids...)
	if err != nil {
		return nil, err
	}
	var toc api.Toc
	if err := json.NewDecoder(d).Decode(&toc); err != nil {
		return nil, fmt.Errorf("failed to decode Toc: %w", err)
	}
	return &toc, nil
}
