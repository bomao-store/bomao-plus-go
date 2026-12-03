// Package security implements JWT tokens and password hashing compatible with
// the original JJWT/BCrypt configuration.
package security

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"bomaos-admin-api-go/internal/web"
)

// Subject is the JWT payload used by both administrator and member tokens.
type Subject struct {
	Username string `json:"username"`
	TenantID *int   `json:"tenantId"`
}

// ErrExpired is returned when the token has expired.
var ErrExpired = errors.New("token expired")

// BuildToken creates an HS256 token whose subject is the JSON serialization of
// the given subject. This is byte-compatible with the Java JwtUtil.
func BuildToken(subject Subject, expireSeconds int64, base64Key string) (string, error) {
	key, err := decodeKey(base64Key)
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(subject)
	if err != nil {
		return "", err
	}
	now := time.Now()
	claims := jwt.MapClaims{
		"sub": string(payload),
		"iat": now.Unix(),
		"exp": now.Add(time.Duration(expireSeconds) * time.Second).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(key)
}

// ParseToken validates a token and returns its subject and expiration.
func ParseToken(tokenString, base64Key string) (Subject, time.Time, error) {
	key, err := decodeKey(base64Key)
	if err != nil {
		return Subject{}, time.Time{}, err
	}
	var subject Subject
	var expires time.Time
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return key, nil
	}, jwt.WithExpirationRequired())
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return Subject{}, time.Time{}, ErrExpired
		}
		return Subject{}, time.Time{}, err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return Subject{}, time.Time{}, errors.New("invalid token")
	}
	sub, _ := claims["sub"].(string)
	if sub == "" {
		return Subject{}, time.Time{}, errors.New("missing subject")
	}
	if err := json.Unmarshal([]byte(sub), &subject); err != nil {
		return Subject{}, time.Time{}, err
	}
	if exp, ok := claims["exp"].(float64); ok {
		expires = time.Unix(int64(exp), 0)
	}
	return subject, expires, nil
}

func decodeKey(base64Key string) ([]byte, error) {
	if strings.TrimSpace(base64Key) == "" {
		return nil, errors.New("empty jwt key")
	}
	if key, err := base64.StdEncoding.DecodeString(base64Key); err == nil && len(key) > 0 {
		return key, nil
	}
	if key, err := base64.RawStdEncoding.DecodeString(base64Key); err == nil && len(key) > 0 {
		return key, nil
	}
	return []byte(base64Key), nil
}

// AccessToken extracts the administrator token from Authorization header or
// the access_token query parameter.
func AccessToken(c *gin.Context) string {
	token := c.GetHeader(web.TokenHeaderName)
	if strings.TrimSpace(token) != "" {
		if strings.HasPrefix(token, web.TokenType) {
			token = strings.TrimSpace(strings.TrimPrefix(token, web.TokenType))
		}
		return token
	}
	return c.Query(web.TokenParamName)
}

// OrderToken extracts the member token from the Token header, tg_access_token
// query parameter, or (for compatibility) the administrator Authorization.
func OrderToken(c *gin.Context) string {
	token := c.GetHeader(web.TGTokenHeaderName)
	if strings.TrimSpace(token) != "" {
		if strings.HasPrefix(token, web.TokenType) {
			token = strings.TrimSpace(strings.TrimPrefix(token, web.TokenType))
		}
		return token
	}
	if token = c.Query(web.TGTokenParamName); strings.TrimSpace(token) != "" {
		return token
	}
	return AccessToken(c)
}

// EncodePassword hashes a plaintext password with BCrypt (cost 10).
func EncodePassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// ComparePassword compares a BCrypt hash and a plaintext password.
func ComparePassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
