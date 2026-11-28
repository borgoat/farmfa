package cmd

import (
	"fmt"
	"time"

	"github.com/borgoat/farmfa/api"
	"github.com/borgoat/farmfa/server"
	"github.com/borgoat/farmfa/session"

	"github.com/labstack/echo/v4"
	"github.com/oapi-codegen/echo-middleware"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func serverCmd(v *viper.Viper) *cobra.Command {

	run := func(cmd *cobra.Command, args []string) error {
		e := echo.New()

		apiObj, err := api.GetSwagger()
		if err != nil {
			return fmt.Errorf("error loading OpenAPI spec: %w", err)
		}
		e.Use(echomiddleware.OapiRequestValidator(apiObj))

		store := session.NewInMemoryStore()
		go func() {
			for range time.Tick(time.Minute) {
				store.GarbageCollect(func(s *api.Session) bool { return time.Now().After(s.ExpiresAt) })
			}
		}()
		oracle := session.NewOracle(store)

		s := server.New(oracle)

		api.RegisterHandlers(e, s)

		err = e.Start(v.GetString("bind-address"))
		if err != nil {
			return fmt.Errorf("failed to start server: %w", err)
		}

		return nil
	}

	c := &cobra.Command{
		Use:     "server",
		Aliases: []string{"serve", "s", "oracle"},
		Short:   "Start the server acting as the farMFA oracle",

		Long: `The oracle is the entity that reconstructs Tocs into TOTP secrets, and generates one-time passwords.
Also called the prover, as defined in [RFC6238].`,

		RunE: run,
	}

	c.Flags().String("bind-address", "localhost:8080", "The address to bind the server")
	_ = v.BindPFlags(c.Flags())
	_ = v.BindEnv("bind-address", "FARMFA_BIND_ADDRESS")
	_ = v.ReadInConfig()

	return c
}
