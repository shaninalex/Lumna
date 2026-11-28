package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"
	api "gitlab.com/shaninalex/lumna/app/adapters/api"
	"gitlab.com/shaninalex/lumna/app/adapters/httpx"
	"gitlab.com/shaninalex/lumna/app/adapters/web"
	"gitlab.com/shaninalex/lumna/app/adapters/ws"
	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/errs"
)

// appRef resolves the application after PersistentPreRunE has built it.
// serve is composition, not an adapter, so it is allowed to see the whole App
// and hand module bridges to the adapters that need them.
type appRef func() *Instance

func serveCmd(resolve core.Resolve, app appRef) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run http server",
		Run: func(cmd *cobra.Command, args []string) {
			cfg := app().Config

			ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()

			// workers
			var workers sync.WaitGroup
			if on, _ := cmd.Flags().GetBool("email-queue"); on {
				fmt.Println("Email queue started")
				workers.Go(func() {
					app().Workers.EmailDispatcher.Run(ctx)
				})
			}

			if on, _ := cmd.Flags().GetBool("refresh-tokens-cleaner"); on {
				fmt.Println("Refresh tokens cleaner started")
				workers.Go(func() {
					app().Workers.RefreshTokensCleaner.Run(ctx)
				})
			}

			// router and routes registration
			log := app().Log
			router := gin.New()
			router.Use(
				httpx.RequestIDMiddleware(),
				httpx.LoggingMiddleware(log),
				httpx.RecoveryMiddleware(log),
			)

			// CSRF: in front of every route, so the server-rendered forms
			// (/setup, /invitation/password) are covered along with the API.
			router.Use(httpx.CrossOriginMiddleware())

			web.RegisterWebRoutes(cfg, resolve, app().Bridges.InvitationVerifier, app().Bridges.PasswordVerifier, router)
			ws.RegisterWebsocketRoute(app().Realtime, app().Bridges.AccessVerifier, router)
			api.RegisterApiRoutes(resolve, app().Bridges.AccessVerifier, api.Config{
				SecureCookies: cfg.SecureCookies(),
			}, router, app().Bridges.PasswordVerifier)

			// server
			srv := &http.Server{
				Addr:    fmt.Sprintf(":%d", cfg.Int("serve.port")),
				Handler: router,
			}

			log.Info("server started", "addr", srv.Addr)
			go func() {
				if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
					log.Error("listen", errs.Attr(err))
					os.Exit(1)
				}
			}()

			<-ctx.Done()

			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			if err := srv.Shutdown(shutdownCtx); err != nil {
				log.Error("server forced to shutdown", errs.Attr(err))
			}

			workersDone := make(chan struct{})
			go func() {
				workers.Wait()
				close(workersDone)
			}()

			select {
			case <-workersDone:
			case <-shutdownCtx.Done():
				log.Warn("workers did not stop in time")
			}

			log.Info("server exiting")
		},
	}

	cmd.Flags().Bool("email-queue", false, "Send queued emails from this process.")
	cmd.Flags().Bool("refresh-tokens-cleaner", false, "Remove expired refresh tokens.")

	return cmd
}
