package oauth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
	"github.com/InfinityScripter/blog-app-mui-backend/internal/utils"
)

var errBrokenToken = errors.New("the consent token is broken")

// profileSealer puts a profile into a token that only this service can read.
// The token is "<random text>.<nonce, tag and encrypted profile>".
type profileSealer struct {
	aead cipher.AEAD
}

func newProfileSealer(secret string) (*profileSealer, error) {
	key := sha256.Sum256([]byte(secret))

	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, fmt.Errorf("oauth: create cipher: %w", err)
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("oauth: create cipher: %w", err)
	}

	return &profileSealer{aead: aead}, nil
}

func (s *profileSealer) seal(profile entities.OAuthProfile) (string, error) {
	text, err := json.Marshal(profile)
	if err != nil {
		return "", fmt.Errorf("oauth: encode profile: %w", err)
	}

	nonce := make([]byte, s.aead.NonceSize())
	_, _ = rand.Read(nonce)

	// The library puts the tag after the text, the token has it before the text.
	sealed := s.aead.Seal(nil, nonce, text, nil)
	split := len(sealed) - s.aead.Overhead()
	packed := slices.Concat(nonce, sealed[split:], sealed[:split])

	return utils.RandomToken() + "." + base64.RawURLEncoding.EncodeToString(packed), nil
}

func (s *profileSealer) open(token string) (entities.OAuthProfile, error) {
	var profile entities.OAuthProfile

	_, encoded, _ := strings.Cut(token, ".")

	packed, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil || len(packed) < s.aead.NonceSize()+s.aead.Overhead() {
		return profile, errBrokenToken
	}

	nonce, rest := packed[:s.aead.NonceSize()], packed[s.aead.NonceSize():]
	tag, encrypted := rest[:s.aead.Overhead()], rest[s.aead.Overhead():]

	text, err := s.aead.Open(nil, nonce, slices.Concat(encrypted, tag), nil)
	if err != nil {
		return profile, errBrokenToken
	}

	if err = json.Unmarshal(text, &profile); err != nil {
		return profile, errBrokenToken
	}

	return profile, nil
}
