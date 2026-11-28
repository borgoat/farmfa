package cmd

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func rootCmd() *cobra.Command {
	c := &cobra.Command{
		Use:          "farmfa",
		Short:        "Far away MFA",
		Long:         "Every flag can also be set with a FARMFA_<FLAG> environment variable, e.g. --totp-secret with FARMFA_TOTP_SECRET.",
		SilenceUsage: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return flagsFromEnv(cmd.Flags())
		},
	}

	c.PersistentFlags().StringP("address", "a", "http://localhost:8080", "The endpoint to the API")
	home, _ := os.UserHomeDir()
	c.PersistentFlags().StringP("identity", "i", filepath.Join(home, ".ssh", "id_ed25519"), "Your age identity file or SSH private key, to decrypt your Toc")

	c.AddCommand(
		serverCmd(),
		dealerCmd(),
		sessionCmd(),
		tocCmd(),
	)

	return c
}

// flagsFromEnv sets every flag missing from the command line from its FARMFA_<FLAG> environment variable.
func flagsFromEnv(flags *pflag.FlagSet) error {
	var err error
	flags.VisitAll(func(f *pflag.Flag) {
		env := "FARMFA_" + strings.ToUpper(strings.ReplaceAll(f.Name, "-", "_"))
		if v, ok := os.LookupEnv(env); ok && !f.Changed && err == nil {
			err = flags.Set(f.Name, v)
		}
	})
	return err
}

// Execute is used by main as entrypoint
func Execute() error {
	return rootCmd().Execute()
}
