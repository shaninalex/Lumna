package identity

import (
	"errors"
	"log/slog"

	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/bus"
	"gitlab.com/shaninalex/lumna/app/modules/identity/contract"
	"gitlab.com/shaninalex/lumna/app/modules/identity/internal/handlers"
	"gitlab.com/shaninalex/lumna/app/modules/identity/internal/infra"
	"gitlab.com/shaninalex/lumna/app/modules/identity/internal/infra/storage"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
	"gitlab.com/shaninalex/lumna/app/platform/database"
)

type Deps struct {
	DB       *database.DB
	Log      *slog.Logger
	Clock    clock.Clock
	EventBus *bus.EventBus
	Mailer   contract.Mailer
	Sessions contract.SessionRevoker
}

type Module struct {
	authenticator *infra.Authenticator
	profiler      *infra.Profiler

	register       *handlers.Register
	passwordChange *handlers.PasswordChange
	accountChange  *handlers.AccountChange
	accountDelete  *handlers.AccountDelete

	profileList       *handlers.ListProfiles
	getProfile        *handlers.GetProfile
	getProfileByEmail *handlers.GetProfileByEmail
}

func New(d Deps) *Module {
	identitiesRepo := storage.NewIdentityRepo(d.DB)
	credentialsRepo := storage.NewCredentialRepo(d.DB)
	hasher := infra.NewHasher()

	return &Module{
		authenticator: infra.NewAuthenticator(identitiesRepo, credentialsRepo, hasher),
		profiler:      infra.NewProfiler(identitiesRepo),

		register:       handlers.NewRegister(identitiesRepo, credentialsRepo, hasher, d.Mailer, d.DB, d.Clock),
		passwordChange: handlers.NewPasswordChange(identitiesRepo, credentialsRepo, hasher, d.EventBus, d.Sessions, d.DB, d.Clock),
		accountChange:  handlers.NewAccountChange(identitiesRepo, d.Clock),
		accountDelete:  handlers.NewAccountDelete(identitiesRepo, credentialsRepo, hasher, d.EventBus, d.Sessions, d.DB, d.Clock),

		profileList:       handlers.NewListProfiles(identitiesRepo),
		getProfile:        handlers.NewGetProfile(identitiesRepo),
		getProfileByEmail: handlers.NewGetProfileByEmail(identitiesRepo),
	}
}

func (m *Module) Name() string { return "identity" }

func (m *Module) Authenticator() contract.Authenticator {
	return m.authenticator
}

func (m *Module) Profiler() contract.Profiler {
	return m.profiler
}

// Register — subscribe on commands/queries/events. With error awareness
func (m *Module) Register(a *core.App) error {
	return errors.Join(
		bus.RegisterCommand(a.Commands, m.register.Handle),
		bus.RegisterCommand(a.Commands, m.passwordChange.Handle),
		bus.RegisterCommand(a.Commands, m.accountChange.Handle),
		bus.RegisterCommand(a.Commands, m.accountDelete.Handle),
		bus.RegisterQuery(a.Queries, m.profileList.Handle),
		bus.RegisterQuery(a.Queries, m.getProfile.Handle),
		bus.RegisterQuery(a.Queries, m.getProfileByEmail.Handle),
	)
}
