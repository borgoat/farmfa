package cmd

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/borgoat/farmfa/deal"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func dealerCmd() *cobra.Command {
	var (
		note       string
		totpSecret string
		players    map[string]string
		threshold  int
	)

	run := func(cmd *cobra.Command, args []string) error {
		if totpSecret == "" {
			var err error
			if totpSecret, err = readSecret(cmd); err != nil {
				return err
			}
		}

		ps := make([]*deal.Player, 0, len(players))
		for name, key := range players {
			recipients, err := parseRecipients(cmd.Context(), key, cmd.ErrOrStderr())
			if err != nil {
				return fmt.Errorf("the key provided for %s is invalid: %w", name, err)
			}
			player, err := deal.NewPlayer(name, deal.EncryptWithAge(recipients...))
			if err != nil {
				return fmt.Errorf("failed to create player %s: %w", name, err)
			}
			ps = append(ps, player)
		}

		tocs, err := deal.CreateTocs(note, totpSecret, ps, threshold)
		if err != nil {
			return fmt.Errorf("failed to generate Tocs: %w", err)
		}

		enc := json.NewEncoder(cmd.OutOrStdout())
		enc.SetIndent("", "  ")
		return enc.Encode(tocs)
	}

	c := &cobra.Command{
		Use:     "dealer",
		Aliases: []string{"deal", "d"},
		Short:   "Split a TOTP secret among multiple players",

		Long: `Create n Tocs from a TOTP secret. These Tocs are then shared with players.
Multiple players will then be able to get together to regenerate a TOTP from these Tocs.

The TOTP secret is read from FARMFA_TOTP_SECRET, --totp-secret, or else standard input.
Prints a JSON object mapping each player to their Toc, encrypted with age and armored.`,

		Args: cobra.NoArgs,
		RunE: run,
	}

	c.Flags().StringVarP(&note, "comment", "c", "", "A note for the Tocs")
	c.Flags().StringVar(&totpSecret, "totp-secret", "", "The TOTP secret (prefer standard input: flags end up in shell history)")
	c.Flags().StringToStringVarP(&players, "players", "p", map[string]string{}, `The players that will receive encrypted Tocs. Map of names -> age public key, SSH public key, or github:<user> for their GitHub SSH keys.`)
	c.Flags().IntVarP(&threshold, "threshold", "t", 3, "The minimum number of Tocs to reconstruct the TOTP")

	return c
}

// readSecret reads the first line of standard input, without echoing it when it is a terminal.
func readSecret(cmd *cobra.Command) (string, error) {
	in := cmd.InOrStdin()
	if f, ok := in.(*os.File); ok && isTerminal(f) {
		_, _ = fmt.Fprint(cmd.ErrOrStderr(), "TOTP secret: ")
		b, err := term.ReadPassword(int(f.Fd()))
		_, _ = fmt.Fprintln(cmd.ErrOrStderr())
		if err != nil {
			return "", fmt.Errorf("failed to read the TOTP secret: %w", err)
		}
		return strings.TrimSpace(string(b)), nil
	}

	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", fmt.Errorf("failed to read the TOTP secret: %w", err)
	}
	return strings.TrimSpace(line), nil
}
