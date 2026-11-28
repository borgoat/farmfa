package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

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

The applicant starts a session with their own Toc, and shares the session ID and TEK
with the other players. Each of them joins with their Toc, until enough Tocs are in.
The applicant then generates the TOTP with the credentials from "session start".

Tocs are the JSON decrypted from the dealer's output, e.g. with "age --decrypt".`,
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
		Long: `Start a session with your Toc, read from toc-file or standard input.

Prints the session credentials as JSON. Share "id" and "tek" with the other players,
but keep the output secret: its "kek" lets anyone generate the TOTP once enough Tocs are in.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var toc api.Toc
			if err := readJSON(cmd, args, &toc); err != nil {
				return fmt.Errorf("failed to read Toc: %w", err)
			}

			body := api.NewSession{TocZero: toc}
			if cmd.Flags().Changed("ttl") {
				body.Ttl = &ttl
			}

			cl, err := newClient(cmd)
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

			return printJSON(cmd, resp.JSON200)
		},
	}

	c.Flags().IntVar(&ttl, "ttl", 60, "Seconds the session can generate TOTPs, starting from the first one")

	return c
}

func sessionJoinCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "join <session-id> <tek> [toc-file]",
		Short: "Join a session with your Toc",
		Long: `Join a session with your Toc, read from toc-file or standard input.

The Toc is encrypted with the session's TEK before it leaves this machine.`,
		Args: cobra.RangeArgs(2, 3),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, tek := args[0], args[1]

			var toc api.Toc
			if err := readJSON(cmd, args[2:], &toc); err != nil {
				return fmt.Errorf("failed to read Toc: %w", err)
			}

			recipient, err := age.ParseX25519Recipient(tek)
			if err != nil {
				return fmt.Errorf("the TEK is not a valid age public key: %w", err)
			}
			encrypted, err := deal.EncryptWithAge(recipient)(&toc)
			if err != nil {
				return err
			}

			cl, err := newClient(cmd)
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
		Use:   "status <session-id>",
		Short: "Show how many Tocs a session has",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cl, err := newClient(cmd)
			if err != nil {
				return err
			}
			resp, err := cl.GetSessionWithResponse(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			if resp.JSON200 == nil {
				return apiError(resp.HTTPResponse, resp.JSONDefault)
			}

			return printJSON(cmd, resp.JSON200)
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

			cl, err := newClient(cmd)
			if err != nil {
				return err
			}
			resp, err := cl.GenerateTotpWithResponse(cmd.Context(), creds.Id, api.SessionKeyEncryptionKey{Kek: creds.Kek})
			if err != nil {
				return err
			}
			if resp.JSON200 == nil {
				return apiError(resp.HTTPResponse, resp.JSONDefault)
			}

			return printJSON(cmd, resp.JSON200)
		},
	}
}

func newClient(cmd *cobra.Command) (*api.ClientWithResponses, error) {
	address, err := cmd.Flags().GetString("address")
	if err != nil {
		return nil, err
	}
	return api.NewClientWithResponses(address)
}

// readJSON decodes v from the file named in args, or from standard input when args is empty or "-".
func readJSON(cmd *cobra.Command, args []string, v any) error {
	r := cmd.InOrStdin()
	if len(args) > 0 && args[0] != "-" {
		f, err := os.Open(args[0])
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		r = f
	}
	return json.NewDecoder(r).Decode(v)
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
