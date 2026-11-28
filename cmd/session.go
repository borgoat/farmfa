package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"filippo.io/age"
	"github.com/spf13/cobra"

	"github.com/borgoat/farmfa/api"
	"github.com/borgoat/farmfa/deal"
)

func sessionCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "session",
		Short: "Generate a TOTP together with the other Toc holders",
		Long: `A session reconstructs a TOTP from Tocs on the oracle, so nobody sees the TOTP secret.

The applicant starts a session with their own Toc, and shares the join token it prints
with the other players. Each of them joins with their Toc, until enough Tocs are in.
The applicant then gets the TOTP.

A Toc is read from a file or standard input, or else from the Tocs imported with "toc import".
Tocs still encrypted by the dealer are decrypted with --identity.`,
	}

	c.AddCommand(
		sessionStartCmd(),
		sessionJoinCmd(),
		sessionStatusCmd(),
		sessionTotpCmd(),
	)

	return c
}

func sessionStartCmd() *cobra.Command {
	var ttl int

	c := &cobra.Command{
		Use:   "start [toc-file]",
		Short: "Start a session with your Toc",
		Long: `Start a session with your Toc.

On a terminal, it shows the token for the other players to join, waits for their Tocs,
then shows the TOTP when you press Enter. The session credentials never leave memory.

Otherwise, it prints the session credentials as JSON for "session totp", and the join token on standard error.
Keep the credentials secret: their "kek" lets anyone generate the TOTP once enough Tocs are in.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			toc, err := readToc(cmd, args, "")
			if err != nil {
				return fmt.Errorf("failed to read Toc: %w", err)
			}

			body := api.NewSession{TocZero: *toc}
			if cmd.Flags().Changed("ttl") {
				body.Ttl = &ttl
			}

			address, err := cmd.Flags().GetString("address")
			if err != nil {
				return err
			}
			cl, err := newClient(address)
			if err != nil {
				return err
			}
			resp, err := cl.CreateSessionWithResponse(cmd.Context(), body)
			if err != nil {
				return err
			}
			if resp.JSON200 == nil {
				return apiError(resp.HTTPResponse, resp.JSONDefault)
			}
			token, err := joinToken(address, resp.JSON200.Id, resp.JSON200.Tek)
			if err != nil {
				return err
			}

			if !isTerminal(cmd.OutOrStdout()) {
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Ask the other players to run:\n  farmfa session join %s\n", token)
				return printJSON(cmd, resp.JSON200)
			}
			return watchSession(cmd, cl, resp.JSON200, token)
		},
	}

	c.Flags().IntVar(&ttl, "ttl", 60, "Seconds the session can generate TOTPs, starting from the first one")

	return c
}

func sessionJoinCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "join <token> [toc-file]",
		Short: "Join a session with your Toc",
		Long: `Join a session with the token from "session start", and your Toc.
The older form "join <session-id> <tek> [toc-file]" still works.

The Toc is encrypted with the session's TEK before it leaves this machine,
and only sent to the oracle at --address: a token for another oracle is refused.`,
		Args: cobra.RangeArgs(1, 3),
		RunE: func(cmd *cobra.Command, args []string) error {
			address, err := cmd.Flags().GetString("address")
			if err != nil {
				return err
			}
			var id, tek string
			if len(args) > 1 && strings.HasPrefix(args[1], "age1") {
				id, tek, args = args[0], args[1], args[2:]
			} else {
				tokenAddress, tokenID, tokenTEK, err := parseJoinToken(args[0])
				if err != nil {
					return err
				}
				// Otherwise a token could send this Toc to any server, encrypted to any key.
				if !sameOracle(tokenAddress, address) {
					return fmt.Errorf("this session is on the oracle at %[1]s, but yours is %[2]s: if you trust %[1]s, join with --address %[1]s", tokenAddress, address)
				}
				id, tek, args = tokenID, tokenTEK, args[1:]
			}
			if len(args) > 1 {
				return fmt.Errorf("too many arguments")
			}

			cl, err := newClient(address)
			if err != nil {
				return err
			}
			s, err := getSession(cmd.Context(), cl, id)
			if err != nil {
				return err
			}
			toc, err := readToc(cmd, args, s.TocGroupId)
			if err != nil {
				return fmt.Errorf("failed to read Toc: %w", err)
			}

			recipient, err := age.ParseX25519Recipient(tek)
			if err != nil {
				return fmt.Errorf("the TEK is not a valid age public key: %w", err)
			}
			encrypted, err := deal.EncryptWithAge(recipient)(toc)
			if err != nil {
				return err
			}

			resp, err := cl.PostTocWithResponse(cmd.Context(), id, api.AddToc{EncryptedToc: encrypted})
			if err != nil {
				return err
			}
			if resp.StatusCode() != http.StatusOK {
				return apiError(resp.HTTPResponse, resp.JSONDefault)
			}

			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Joined session %s\n", id)
			return err
		},
	}
}

func sessionStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status <session-id|token>",
		Short: "Show how many Tocs a session has",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			address, err := cmd.Flags().GetString("address")
			if err != nil {
				return err
			}
			id := args[0]
			if tokenAddress, tokenID, _, err := parseJoinToken(id); err == nil {
				address, id = tokenAddress, tokenID
			}
			cl, err := newClient(address)
			if err != nil {
				return err
			}
			s, err := getSession(cmd.Context(), cl, id)
			if err != nil {
				return err
			}
			return printJSON(cmd, s)
		},
	}
}

func sessionTotpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "totp [credentials-file]",
		Short: "Generate the TOTP of a session",
		Long:  `Generate the TOTP with the credentials printed by "session start", read from credentials-file or standard input.`,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var creds api.SessionCredentials
			if err := readJSON(cmd, args, &creds); err != nil {
				return fmt.Errorf("failed to read session credentials: %w", err)
			}

			address, err := cmd.Flags().GetString("address")
			if err != nil {
				return err
			}
			cl, err := newClient(address)
			if err != nil {
				return err
			}
			code, err := generateTotp(cmd.Context(), cl, &creds)
			if err != nil {
				return err
			}
			return printJSON(cmd, code)
		},
	}
}

func newClient(address string) (*api.ClientWithResponses, error) {
	return api.NewClientWithResponses(address, api.WithHTTPClient(&http.Client{Timeout: 10 * time.Second}))
}

func getSession(ctx context.Context, cl *api.ClientWithResponses, id string) (*api.Session, error) {
	resp, err := cl.GetSessionWithResponse(ctx, id)
	if err != nil {
		return nil, err
	}
	if resp.JSON200 == nil {
		return nil, apiError(resp.HTTPResponse, resp.JSONDefault)
	}
	return resp.JSON200, nil
}

func generateTotp(ctx context.Context, cl *api.ClientWithResponses, creds *api.SessionCredentials) (*api.TOTPCode, error) {
	resp, err := cl.GenerateTotpWithResponse(ctx, creds.Id, api.SessionKeyEncryptionKey{Kek: creds.Kek})
	if err != nil {
		return nil, err
	}
	if resp.JSON200 == nil {
		return nil, apiError(resp.HTTPResponse, resp.JSONDefault)
	}
	return resp.JSON200, nil
}

// readInput reads the file named in args, or standard input when args is empty or "-".
func readInput(cmd *cobra.Command, args []string) ([]byte, error) {
	if len(args) > 0 && args[0] != "-" {
		return os.ReadFile(args[0])
	}
	return io.ReadAll(cmd.InOrStdin())
}

// readJSON decodes v from the file named in args, or from standard input when args is empty or "-".
func readJSON(cmd *cobra.Command, args []string, v any) error {
	b, err := readInput(cmd, args)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func printJSON(cmd *cobra.Command, v any) error {
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func apiError(resp *http.Response, body *api.DefaultError) error {
	if body != nil {
		return fmt.Errorf("%s: %s", body.Code, body.Message)
	}
	return fmt.Errorf("unexpected response from the oracle: %s", resp.Status)
}
