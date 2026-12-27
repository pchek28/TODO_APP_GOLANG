package core_sso

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	core_auth "github.com/pchek28/TODO_APP_GOLANG/internal/core/auth"
	core_logger "github.com/pchek28/TODO_APP_GOLANG/internal/core/logger"
	ssov1 "github.com/pchek28/protos/gen/go/sso"
	"go.uber.org/zap"
)

const (
	keysTTL            = 10 * time.Minute
	minRefreshInterval = 10 * time.Second
	fetchTimeout       = 3 * time.Second
	leeway             = 30 * time.Second
)

type Verifier struct {
	client ssov1.AuthClient
	issuer string
	log    *core_logger.Logger

	fetchMu sync.Mutex

	mu        sync.RWMutex
	keys      map[string]ed25519.PublicKey
	fetchedAt time.Time
	lastTry   time.Time
	lastErr   error
}

type claims struct {
	IsAdmin bool `json:"is_admin"`
	jwt.RegisteredClaims
}

func NewVerifier(client ssov1.AuthClient, issuer string, log *core_logger.Logger) *Verifier {
	return &Verifier{
		client: client,
		issuer: issuer,
		log:    log,
		keys:   map[string]ed25519.PublicKey{},
	}
}

func (v *Verifier) Verify(ctx context.Context, raw string) (core_auth.Identify, error) {
	var c claims

	token, err := jwt.ParseWithClaims(raw, &c,
		func(t *jwt.Token) (any, error) {
			kid, _ := t.Header["kid"].(string)
			return v.keyFor(ctx, kid)
		},
		jwt.WithValidMethods([]string{"EdDSA"}),
		jwt.WithIssuer(v.issuer),
		jwt.WithLeeway(leeway))
	if err != nil {
		if errors.Is(err, core_auth.ErrUnavailable) {
			return core_auth.Identify{}, core_auth.ErrUnavailable
		}
		return core_auth.Identify{}, fmt.Errorf("%w: %v", core_auth.ErrUnauthorized, err)
	}
	if !token.Valid {
		return core_auth.Identify{}, core_auth.ErrUnauthorized
	}

	sub, err := uuid.Parse(c.Subject)
	if err != nil {
		return core_auth.Identify{}, fmt.Errorf("%w: bad subject", core_auth.ErrUnauthorized)
	}

	return core_auth.Identify{UserID: sub, IsAdmin: c.IsAdmin}, nil
}

func (v *Verifier) keyFor(ctx context.Context, kid string) (ed25519.PublicKey, error) {
	if kid == "" {
		return nil, errors.New("token has no kid")
	}

	v.mu.RLock()
	key, ok := v.keys[kid]
	fresh := time.Since(v.fetchedAt) < keysTTL
	v.mu.RUnlock()

	if ok && fresh {
		return key, nil
	}

	refreshErr := v.refresh(ctx)

	v.mu.RLock()
	key, ok = v.keys[kid]
	v.mu.RUnlock()

	if ok {
		return key, nil
	}
	if refreshErr != nil {
		return nil, core_auth.ErrUnavailable
	}
	return nil, fmt.Errorf("unknown key id %q", kid)
}

func (v *Verifier) refresh(ctx context.Context) error {
	v.fetchMu.Lock()
	defer v.fetchMu.Unlock()

	v.mu.RLock()
	recent := time.Since(v.lastTry) < minRefreshInterval
	lastErr := v.lastErr
	v.mu.RUnlock()

	if recent {
		return lastErr
	}

	err := v.fetch(ctx)
	if err != nil {
		v.log.Warn("failed to refrrsh sso sighing keys", zap.Error(err))
	}

	v.mu.Lock()
	v.lastTry = time.Now()
	v.lastErr = err
	v.mu.Unlock()

	return err
}

func (v *Verifier) fetch(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()

	resp, err := v.client.GetJWKS(ctx, &ssov1.GetJWKSRequest{})
	if err != nil {
		return fmt.Errorf("get jwks: %w", err)
	}

	keys := make(map[string]ed25519.PublicKey, len(resp.GetKeys()))
	for _, k := range resp.GetKeys() {
		if k.GetKty() != "OKP" || k.GetCrv() != "Ed25519" {
			v.log.Warn("skipping jwks key: unsupported type",
				zap.String("kid", k.GetKid()), zap.String("kty", k.GetKty()), zap.String("crv", k.GetCrv()))
			continue
		}
		x, err := base64.RawURLEncoding.DecodeString(k.GetX())
		if err != nil || len(x) != ed25519.PublicKeySize {
			v.log.Warn("skipping jwks key: bad x",
				zap.String("kid", k.GetKid()), zap.Int("x_len", len(k.GetX())), zap.Error(err))
			continue
		}
		keys[k.GetKid()] = ed25519.PublicKey(x)
	}
	if len(keys) == 0 {
		return errors.New("jwks contains no usable keys")
	}

	v.mu.Lock()
	v.keys = keys
	v.fetchedAt = time.Now()
	v.mu.Unlock()

	return nil
}
