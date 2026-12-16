package bootstrap

import (
	"context"
	"fmt"
	"os"
	"runtime/debug"
	"time"

	"github.com/spf13/cobra"
	"gitlab.com/shaninalex/lumna/app/adapters/cli"
	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/errs"
	"gitlab.com/shaninalex/lumna/app/platform/config"
)

func RunCLI(assets Assets) (code int) {
	root, cleanup := NewCLI(assets)
	defer cleanup()

	defer func() {
		if r := recover(); r != nil {
			code = 1
			fmt.Fprintf(os.Stderr, "panic: %v\n%s", r, debug.Stack())
		}
	}()

	if err := root.Execute(); err != nil {
		if errCode := errs.CodeOf(err); errCode != "" {
			fmt.Fprintf(os.Stderr, "Error [%s]: %s\n", errCode, err)
		} else {
			fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		}
		return 1
	}
	return 0
}

func NewCLI(assets Assets) (*cobra.Command, func()) {
	var app *Instance

	root := &cobra.Command{
		Use:           "lumna",
		Version:       assets.Build.String(),
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			path, _ := cmd.Flags().GetString("config")
			cfg := config.ReadConfig(path)
			var err error
			app, err = New(cfg, assets)

			return err
		},
	}

	root.PersistentFlags().String("config", "", "Path to config yaml")
	resolve := core.Resolve(func() *core.App { return app.Core })
	getApp := func() *Instance { return app }

	root.AddCommand(
		// Composition. 2 very different application entrypoint.
		serveCmd(resolve, getApp, assets.Build),
		migrateCmd(getApp, assets),

		// regular cli commands
		cli.NewIdentitiesRootCmd(resolve),
		cli.NewWorkspaceRootCmd(resolve),
		cli.NewProjectRootCmd(resolve),
		cli.NewScopeRootCmd(resolve),
		cli.NewStageRootCmd(resolve),
	)

	cleanup := func() {
		if app != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = app.Close(ctx)
		}
	}
	return root, cleanup
}
