package token

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

/**
 * Claims is the data stored inside a login token.
 * Subject (sub) holds the user id.
 */
type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

/**
 * Manager creates and checks login tokens (JWT, signed with HS256).
 */
type Manager struct {
	secret []byte
	ttl    time.Duration
}

/**
 * NewManager checks the secret is long enough and returns a Manager.
 */
func NewManager(secret string, ttl time.Duration) (*Manager, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT_SECRET must be at least 32 characters (openssl rand -hex 32)")
	}
	return &Manager{secret: []byte(secret), ttl: ttl}, nil
}

/**
 * Issue creates a token for the user that expires after the TTL.
 */
func (t *Manager) Issue(userID int64, role string) (string, time.Time, error) {
	now := time.Now()
	expires := now.Add(t.ttl)

	claims := Claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expires),
		},
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
	return signed, expires, err
}

/**
 * Parse checks the token's signature and expiry and returns the user id.
 * Only HS256 is accepted, so a token cannot pick a weaker algorithm.
 */
func (t *Manager) Parse(token string) (int64, error) {
	var claims Claims
	_, err := jwt.ParseWithClaims(token, &claims,
		func(*jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(claims.Subject, 10, 64)
}
