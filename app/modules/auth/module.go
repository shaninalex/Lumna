package auth

import (
	"errors"
	"log/slog"
	"time"

	"gitlab.com/shaninalex/lumna/app/core"
	"gitlab.com/shaninalex/lumna/app/core/actor"
	"gitlab.com/shaninalex/lumna/app/core/bus"
	"gitlab.com/shaninalex/lumna/app/core/secure"
	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/handlers"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/infra"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/infra/storage"
	"gitlab.com/shaninalex/lumna/app/platform/clock"
	"gitlab.com/shaninalex/lumna/app/platform/database"
)

type Deps struct {
	DB     *database.DB
	Log    *slog.Logger
	Clock  clock.Clock
	Secret []byte

	IdleTTL       time.Duration
	AbsoluteTTL   time.Duration
	SudoTTL       time.Duration
	TouchInterval time.Duration
	InvitationTTL time.Duration
	Issuer        string

	Identities   contract.IdentityAuthenticator
	Disconnector contract.SessionDisconnector
}

type Module struct {
	sessionVerifier    contract.Verifier[actor.Actor]
	invitationVerifier contract.Verifier[contract.InvitationClaims]
	passwordVerifier   contract.PasswordVerifier

	emailLogin          *handlers.EmailLogin
	logout              *handlers.Logout
	rotateSession       *handlers.RotateSession
	elevateSession      *handlers.ElevateSession
	invitationSession   *handlers.InvitationSession
	sessionRevoke       *handlers.SessionRevoke
	sessionRevokeOthers *handlers.SessionRevokeOthers
	sessionList         *handlers.SessionList
	identityEvents      *handlers.IdentityEventHandler

	sessionsCleaner *infra.SessionsCleaner
}

const (
	hkdfPurposeSessionHMAC = "session-hmac"
	kindInvitation         = "invitation"
)

func New(d Deps) (*Module, error) {
	sessionKey, err := secure.DeriveKey(d.Secret, hkdfPurposeSessionHMAC)
	if err != nil {
		return nil, err
	}

	sessionRepo := storage.NewSessionRepo(d.DB)
	sessionTokens := infra.NewSessionTokens(sessionKey)
	issuer := handlers.NewSessionIssuer(sessionTokens, sessionRepo, d.IdleTTL, d.AbsoluteTTL, d.SudoTTL)

	signer := secure.NewSigner(d.Secret, d.Issuer)
	invitationCodec := secure.NewCodec[contract.InvitationClaims](signer, kindInvitation, d.InvitationTTL)

	rotate := handlers.NewRotateSession(issuer, sessionRepo, d.Disconnector, d.Clock)

	return &Module{
		sessionVerifier:    infra.NewSessionVerifier(sessionTokens, sessionRepo, d.Clock, d.Log, d.IdleTTL, d.TouchInterval),
		invitationVerifier: infra.NewVerifier(invitationCodec, infra.Identity[contract.InvitationClaims]),
		passwordVerifier:   infra.NewPasswordVerifier(),

		emailLogin:          handlers.NewEmailLogin(d.Identities, issuer, sessionTokens, sessionRepo, d.Disconnector, d.Clock),
		logout:              handlers.NewLogout(sessionTokens, sessionRepo, d.Disconnector, d.Clock),
		rotateSession:       rotate,
		elevateSession:      handlers.NewElevateSession(d.Identities, rotate),
		invitationSession:   handlers.NewInvitationSession(invitationCodec, d.Clock),
		sessionRevoke:       handlers.NewSessionRevoke(sessionRepo, d.Disconnector, d.Clock),
		sessionRevokeOthers: handlers.NewSessionRevokeOthers(sessionRepo, d.Disconnector, d.Clock),
		sessionList:         handlers.NewSessionList(sessionRepo, d.Clock),
		identityEvents:      handlers.NewIdentityEventHandler(sessionRepo, d.Disconnector),

		sessionsCleaner: infra.NewSessionsCleaner(sessionRepo, d.Log, d.Clock),
	}, nil
}

func (m *Module) Name() string { return "auth" }

func (m *Module) SessionVerifier() contract.Verifier[actor.Actor] { return m.sessionVerifier }

func (m *Module) InvitationVerifier() contract.Verifier[contract.InvitationClaims] {
	return m.invitationVerifier
}

func (m *Module) PasswordVerifier() contract.PasswordVerifier { return m.passwordVerifier }

func (m *Module) SessionsCleaner() contract.SessionsCleaner { return m.sessionsCleaner }

func (m *Module) Register(a *core.App) error {
	return errors.Join(
		bus.RegisterCommand(a.Commands, m.emailLogin.Handle),
		bus.RegisterCommand(a.Commands, m.logout.Handle),
		bus.RegisterCommand(a.Commands, m.rotateSession.Handle),
		bus.RegisterCommand(a.Commands, m.elevateSession.Handle),
		bus.RegisterCommand(a.Commands, m.invitationSession.Handle),
		bus.RegisterCommand(a.Commands, m.sessionRevoke.Handle),
		bus.RegisterCommand(a.Commands, m.sessionRevokeOthers.Handle),
		bus.RegisterQuery(a.Queries, m.sessionList.Handle),
		bus.Subscribe(a.Events, m.identityEvents.OnPasswordChanged),
		bus.Subscribe(a.Events, m.identityEvents.OnIdentityDeactivated),
		bus.Subscribe(a.Events, m.identityEvents.OnIdentityDeleted),
	)
}
