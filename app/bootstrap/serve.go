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
	"gitlab.com/shaninalex/lumna/app/platform/config"
)

type appRef func() *Instance

func allowedWSOrigins(cfg config.Interface) []string {
	origins := append([]string(nil), cfg.StringSlice("serve.allowed_origins")...)
	if u := cfg.String("serve.url"); u != "" {
		origins = append(origins, u)
	}
	return origins
}

func serveCmd(resolve core.Resolve, app appRef, build BuildInfo) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run http server",
		Run: func(cmd *cobra.Command, args []string) {
			cfg := app().Config

			ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()

			var workers sync.WaitGroup
			workers.Go(func() {
				app().Workers.SessionsCleaner.Run(ctx)
			})
			workers.Go(func() {
				app().Workers.Outbox.Run(ctx)
			})

			if on, _ := cmd.Flags().GetBool("email-queue"); on {
				fmt.Println("Email queue started")
				workers.Go(func() {
					app().Workers.EmailDispatcher.Run(ctx)
				})
			}

			log := app().Log
			router := gin.New()
			router.Use(
				httpx.RequestIDMiddleware(),
				httpx.LoggingMiddleware(log),
				httpx.RecoveryMiddleware(log),
				httpx.CrossOriginMiddleware(),
			)

			web.RegisterWebRoutes(cfg, resolve, app().Bridges.InvitationVerifier, router)
			ws.RegisterWebsocketRoute(app().Realtime, app().Bridges.SessionVerifier, ws.Config{
				AllowedOrigins: allowedWSOrigins(cfg),
				SecureCookies:  cfg.SecureCookies(),
			}, router)
			api.RegisterApiRoutes(resolve, app().Bridges.SessionVerifier, api.Config{
				SecureCookies: cfg.SecureCookies(),
				Build: api.BuildInfo{
					Version:   build.Version,
					Commit:    build.Commit,
					BuildDate: build.BuildDate,
				},
			}, router)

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

	return cmd
}
