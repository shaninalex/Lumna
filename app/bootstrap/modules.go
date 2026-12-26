package bootstrap

import (
	"errors"
	"log/slog"
	"time"

	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/actor"
	"gitlab.com/shaninalex/lumna/app/core/bus"
	"gitlab.com/shaninalex/lumna/app/modules/auth"
	authc "gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/modules/identity"
	"gitlab.com/shaninalex/lumna/app/modules/journal"
	"gitlab.com/shaninalex/lumna/app/modules/notifications"
	notificationsc "gitlab.com/shaninalex/lumna/app/modules/notifications/contract"
	"gitlab.com/shaninalex/lumna/app/modules/tracker"
	"gitlab.com/shaninalex/lumna/app/modules/workspace"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
	"gitlab.com/shaninalex/lumna/app/platform/config"
	"gitlab.com/shaninalex/lumna/app/platform/database"
	"gitlab.com/shaninalex/lumna/app/platform/mail"
	"gitlab.com/shaninalex/lumna/app/platform/outbox"
	"gitlab.com/shaninalex/lumna/app/platform/realtime"
)

const (
	defaultIdleTTL       = 14 * 24 * time.Hour
	defaultAbsoluteTTL   = 30 * 24 * time.Hour
	defaultSudoTTL       = 15 * time.Minute
	defaultTouchInterval = time.Hour
	tokenIssuer          = "lumna"
	exampleSecretKey     = "a-string-secret-at-least-256-bits-long"
	minProdSecretBytes   = 32
)

type Bridges struct {
	SessionVerifier    authc.Verifier[actor.Actor]
	InvitationVerifier authc.Verifier[authc.InvitationClaims]
}

type Workers struct {
	EmailDispatcher notificationsc.EmailDispatcher
	SessionsCleaner authc.SessionsCleaner
	Outbox          *outbox.Worker
}

func validateConfig(cfg config.Interface) error {
	secret := cfg.AuthSecret()
	if len(secret) == 0 {
		return errors.New("bootstrap: secret_key is empty")
	}
	if cfg.Env() == config.EnvironmentProd {
		if len(secret) < minProdSecretBytes {
			return errors.New("bootstrap: secret_key must be at least 32 bytes in prod")
		}
		if secret == exampleSecretKey {
			return errors.New("bootstrap: example secret_key is not allowed in prod")
		}
		if !cfg.SecureCookies() {
			return errors.New("bootstrap: serve.secure_cookies must be true in prod")
		}
	}
	return nil
}

func buildModules(
	cfg config.Interface,
	db *database.DB,
	log *slog.Logger,
	clk clock.Clock,
	e *bus.EventBus,
	hub *realtime.Hub,
) ([]core.Module, Bridges, Workers, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, Bridges{}, Workers{}, err
	}

	disconnector := sessionDisconnector{hub: hub}

	identityModule := identity.New(identity.Deps{
		DB:       db,
		Log:      log,
		Clock:    clk,
		EventBus: e,
		Sessions: auth.NewSessionRevoker(db, disconnector),
	})

	authModule, err := auth.New(auth.Deps{
		DB:            db,
		Log:           log,
		Clock:         clk,
		Secret:        cfg.AuthSecret(),
		IdleTTL:       minutesOr(cfg.Int("auth.idle_ttl"), defaultIdleTTL),
		AbsoluteTTL:   minutesOr(cfg.Int("auth.absolute_ttl"), defaultAbsoluteTTL),
		SudoTTL:       minutesOr(cfg.Int("auth.sudo_ttl"), defaultSudoTTL),
		TouchInterval: defaultTouchInterval,
		InvitationTTL: 15 * time.Minute,
		Issuer:        tokenIssuer,
		Identities:    identityModule.Authenticator(),
		Disconnector:  disconnector,
	})
	if err != nil {
		return nil, Bridges{}, Workers{}, err
	}

	trackerModule := tracker.New(tracker.Deps{
		DB:       db,
		Log:      log,
		Clock:    clk,
		Profiler: identityModule.Profiler(),
		EventBus: e,
	})

	workspaceModule := workspace.New(workspace.Deps{
		DB:       db,
		Log:      log,
		Clock:    clk,
		Profiler: identityModule.Profiler(),
		EventBus: e,
	})

	journalModule := journal.New(journal.Deps{
		DB:    db,
		Log:   log,
		Clock: clk,
	})

	notificationsModule := notifications.New(notifications.Deps{
		DB:       db,
		Log:      log,
		Clock:    clk,
		EventBus: e,
		Pusher:   notificationPusher{hub: hub},
		Sender:   mail.NewSender(cfg.EmailConfig()),
		BaseUrl:  cfg.String("serve.url"),
	})

	modules := []core.Module{
		identityModule,
		authModule,
		trackerModule,
		workspaceModule,
		journalModule,
		notificationsModule,
	}

	bridges := Bridges{
		SessionVerifier:    authModule.SessionVerifier(),
		InvitationVerifier: authModule.InvitationVerifier(),
	}

	workers := Workers{
		EmailDispatcher: notificationsModule.EmailDispatcher(),
		SessionsCleaner: authModule.SessionsCleaner(),
	}

	return modules, bridges, workers, nil
}

func minutesOr(minutes int, fallback time.Duration) time.Duration {
	if minutes <= 0 {
		return fallback
	}
	return time.Duration(minutes) * time.Minute
}
