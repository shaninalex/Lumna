package infra

import (
	"fmt"
	"strings"

	"gitlab.com/shaninalex/lumna/app/core/secure"
	"gitlab.com/shaninalex/lumna/app/modules/auth/internal/domain"
)

const SessionTokenPrefix = "lmn_ses_"

type SessionTokens struct {
	key []byte
}

var _ domain.SessionTokens = (*SessionTokens)(nil)

func NewSessionTokens(hmacKey []byte) *SessionTokens {
	return &SessionTokens{key: hmacKey}
}

func (t *SessionTokens) Generate() (string, string, error) {
	plain, err := secure.NewPrefixedOpaque(SessionTokenPrefix)
	if err != nil {
		return "", "", fmt.Errorf("auth: generate session token: %w", err)
	}
	return plain, t.Hash(plain), nil
}

func (t *SessionTokens) Hash(plain string) string {
	return secure.HMACOpaque(t.key, plain)
}

func (t *SessionTokens) ValidFormat(plain string) bool {
	return strings.HasPrefix(plain, SessionTokenPrefix) && len(plain) > len(SessionTokenPrefix)
}
