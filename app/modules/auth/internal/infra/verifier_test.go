package infra_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"gitlab.com/shaninalex/lumna/app/core/secure"
	"gitlab.com/shaninalex/lumna/app/modules/auth/contract"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/domain"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/infra"
)

type fakeSessionRepo struct {
	sessions map[string]domain.Session
	touched  int
}

func (f *fakeSessionRepo) Save(_ context.Context, s domain.Session) (domain.Session, error) {
	f.sessions[s.TokenHash] = s
	return s, nil
}
func (f *fakeSessionRepo) ByID(_ context.Context, _ int) (domain.Session, error) {
	return domain.Session{}, domain.ErrSessionNotFound
}
func (f *fakeSessionRepo) ByTokenHash(_ context.Context, hash string) (domain.Session, error) {
	s, ok := f.sessions[hash]
	if !ok {
		return domain.Session{}, domain.ErrSessionInvalid
	}
	return s, nil
}
func (f *fakeSessionRepo) ListActiveByIdentity(_ context.Context, _ int, _ time.Time) ([]domain.Session, error) {
	return nil, nil
}
func (f *fakeSessionRepo) Touch(_ context.Context, id int, lastSeenAt, idleExpiresAt time.Time) error {
	f.touched++
	for h, s := range f.sessions {
		if s.ID == id {
			s.LastSeenAt = lastSeenAt
			s.IdleExpiresAt = idleExpiresAt
			f.sessions[h] = s
		}
	}
	return nil
}
func (f *fakeSessionRepo) RevokeByIdentity(_ context.Context, _, _ int, _ time.Time, _ string) (int, error) {
	return 0, nil
}
func (f *fakeSessionRepo) DeleteExpiredOrRevokedBefore(_ context.Context, _ time.Time, _ int) (int64, error) {
	return 0, nil
}

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

func TestSessionVerifier(t *testing.T) {
	key, err := secure.DeriveKey([]byte("0123456789abcdef0123456789abcdef"), "session-hmac")
	if err != nil {
		t.Fatal(err)
	}
	tokens := infra.NewSessionTokens(key)
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	clk := &fakeClock{now: now}
	repo := &fakeSessionRepo{sessions: map[string]domain.Session{}}

	plain, hash, err := tokens.Generate()
	if err != nil {
		t.Fatal(err)
	}
	sess := domain.NewSession(42, hash, "127.0.0.1", "test-agent", now, 7*24*time.Hour, 30*24*time.Hour, 15*time.Minute)
	sess.ID = 7
	repo.sessions[hash] = sess

	v := infra.NewSessionVerifier(tokens, repo, clk, nil, 7*24*time.Hour, time.Hour)

	a, err := v.Verify(context.Background(), plain)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if a.IdentityID != 42 || a.SessionID != 7 {
		t.Fatalf("got actor %+v, want IdentityID=42 SessionID=7", a)
	}
	if !a.HasSudo(now) {
		t.Error("expected fresh session to have active sudo")
	}
	if repo.touched != 0 {
		t.Errorf("touched = %d, want 0 within touch interval", repo.touched)
	}

	clk.now = now.Add(2 * time.Hour)
	a, err = v.Verify(context.Background(), plain)
	if err != nil {
		t.Fatalf("Verify() after 2h error = %v", err)
	}
	if a.HasSudo(clk.now) {
		t.Error("expected sudo to be expired after 2h")
	}
	if repo.touched != 1 {
		t.Errorf("touched = %d, want 1 after touch interval", repo.touched)
	}

	clk.now = now.Add(31 * 24 * time.Hour)
	if _, err := v.Verify(context.Background(), plain); !errors.Is(err, domain.ErrSessionExpired) {
		t.Errorf("expired session err = %v, want %v", err, domain.ErrSessionExpired)
	}
}

func TestSessionVerifierRejections(t *testing.T) {
	key, _ := secure.DeriveKey([]byte("0123456789abcdef0123456789abcdef"), "session-hmac")
	tokens := infra.NewSessionTokens(key)
	now := time.Now()
	clk := &fakeClock{now: now}
	repo := &fakeSessionRepo{sessions: map[string]domain.Session{}}

	revokedPlain, revokedHash, _ := tokens.Generate()
	revoked := domain.NewSession(1, revokedHash, "", "", now, time.Hour, 2*time.Hour, 0)
	revoked.Revoke(now, domain.RevokeReasonLogout)
	repo.sessions[revokedHash] = revoked

	v := infra.NewSessionVerifier(tokens, repo, clk, nil, time.Hour, time.Hour)

	if _, err := v.Verify(context.Background(), ""); !errors.Is(err, domain.ErrSessionInvalid) {
		t.Errorf("empty token err = %v, want %v", err, domain.ErrSessionInvalid)
	}
	if _, err := v.Verify(context.Background(), "not-a-session"); !errors.Is(err, domain.ErrSessionInvalid) {
		t.Errorf("bad prefix err = %v, want %v", err, domain.ErrSessionInvalid)
	}
	if _, err := v.Verify(context.Background(), "lmn_ses_unknown"); !errors.Is(err, domain.ErrSessionInvalid) {
		t.Errorf("unknown token err = %v, want %v", err, domain.ErrSessionInvalid)
	}
	if _, err := v.Verify(context.Background(), revokedPlain); !errors.Is(err, domain.ErrSessionRevoked) {
		t.Errorf("revoked token err = %v, want %v", err, domain.ErrSessionRevoked)
	}
}

func TestInvitationVerifier(t *testing.T) {
	signer := secure.NewSigner([]byte("test-secret-key"), "test-issuer")
	codec := secure.NewCodec[contract.InvitationClaims](signer, "invitation", 15*time.Minute)
	verifier := infra.NewVerifier(codec, infra.Identity[contract.InvitationClaims])

	want := contract.InvitationClaims{Email: "new@example.com", Role: "member", WorkspaceId: 1, InvitationID: 1}
	token, _, err := codec.Issue(want, time.Now())
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	got, err := verifier.Verify(context.Background(), token)
	if err != nil {
		t.Fatalf("Verify() error = %v", err)
	}
	if got != want {
		t.Errorf("Verify() = %+v, want %+v", got, want)
	}
	if _, err := verifier.Verify(context.Background(), ""); !errors.Is(err, domain.ErrBadInvitationToken) {
		t.Errorf("empty token err = %v, want %v", err, domain.ErrBadInvitationToken)
	}
}

func TestInvitationClaimsValidate(t *testing.T) {
	for name, tc := range map[string]struct {
		claims  contract.InvitationClaims
		wantErr bool
	}{
		"valid":        {contract.InvitationClaims{Email: "a@b.c", Role: "member", WorkspaceId: 1, InvitationID: 1}, false},
		"quoted local": {contract.InvitationClaims{Email: `"a:b"@b.c`, Role: "member", WorkspaceId: 1, InvitationID: 1}, false},
		"bad email":    {contract.InvitationClaims{Email: "nope", Role: "member", WorkspaceId: 1, InvitationID: 1}, true},
		"missing ids":  {contract.InvitationClaims{Email: "a@b.c"}, true},
	} {
		t.Run(name, func(t *testing.T) {
			if err := tc.claims.Validate(); (err != nil) != tc.wantErr {
				t.Errorf("Validate() err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
