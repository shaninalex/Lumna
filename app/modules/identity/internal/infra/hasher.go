package infra

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"gitlab.com/shaninalex/lumna/app/modules/identity/internal/domain"
	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"
)

const (
	argonMemory  uint32 = 19 * 1024 // 19 MiB (OWASP recommended baseline)
	argonTime    uint32 = 2
	argonThreads uint8  = 1
	argonSaltLen        = 16
	argonKeyLen  uint32 = 32
)

var errPasswordMismatch = errors.New("password mismatch")

type Hasher struct{}

func NewHasher() *Hasher {
	return &Hasher{}
}

func (s *Hasher) Hash(plain string) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	key := argon2.IDKey([]byte(plain), salt, argonTime, argonMemory, argonThreads, argonKeyLen)

	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		argonMemory,
		argonTime,
		argonThreads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

func (s *Hasher) Verify(hash, plain string) error {
	if hash == "" || len(plain) > domain.MaxPasswordLength {
		return errPasswordMismatch
	}

	if strings.HasPrefix(hash, "$argon2id$") {
		return verifyArgon2id(hash, plain)
	}

	if strings.HasPrefix(hash, "$2a$") || strings.HasPrefix(hash, "$2b$") || strings.HasPrefix(hash, "$2y$") {
		return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain))
	}

	return errPasswordMismatch
}

func verifyArgon2id(encoded, plain string) error {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return errPasswordMismatch
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return errPasswordMismatch
	}

	var memory, iterations uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &threads); err != nil {
		return errPasswordMismatch
	}
	if memory == 0 || iterations == 0 || threads == 0 {
		return errPasswordMismatch
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) == 0 {
		return errPasswordMismatch
	}

	expected, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(expected) == 0 {
		return errPasswordMismatch
	}

	derived := argon2.IDKey([]byte(plain), salt, iterations, memory, threads, uint32(len(expected)))
	if subtle.ConstantTimeCompare(derived, expected) != 1 {
		return errPasswordMismatch
	}

	return nil
}
