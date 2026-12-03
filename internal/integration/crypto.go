package integration

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"time"
)

const (
	HeaderApiKey    = "Dujiao-Next-Api-Key"
	HeaderTimestamp = "Dujiao-Next-Timestamp"
	HeaderSignature = "Dujiao-Next-Signature"

	// MaxTimestampSkew is the allowed clock difference for signed requests.
	MaxTimestampSkew = 60
)

// DeriveKey builds a 32-byte AES key from the configured integration secret.
// When the dedicated secret is empty, the JWT signing key is used as a stable
// fallback so existing deployments do not need a new mandatory variable.
func DeriveKey(integrationSecret, tokenKey string) []byte {
	source := integrationSecret
	if source == "" {
		source = tokenKey
	}
	sum := sha256.Sum256([]byte("bomaos-integration:" + source))
	return sum[:]
}

// EncryptSecret encrypts a secret with AES-256-GCM and returns base64 text.
func EncryptSecret(key []byte, plaintext string) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// DecryptSecret decrypts a value produced by EncryptSecret.
func DecryptSecret(key []byte, encoded string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", fmt.Errorf("ciphertext too short")
	}
	nonce, ciphertext := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// Sign generates the HMAC-SHA256 signature used by the dujiao-next upstream
// protocol: sign = HMAC(secret, method + "\n" + path + "\n" + timestamp + "\n" + md5(body)).
func Sign(secret, method, path string, timestamp int64, body []byte) string {
	digest := md5.Sum(body)
	signString := fmt.Sprintf("%s\n%s\n%d\n%s", method, path, timestamp, hex.EncodeToString(digest[:]))
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signString))
	return hex.EncodeToString(mac.Sum(nil))
}

// Verify checks an HMAC signature in constant time.
func Verify(secret, method, path, signature string, timestamp int64, body []byte) bool {
	expected := Sign(secret, method, path, timestamp, body)
	return hmac.Equal([]byte(expected), []byte(signature))
}

// TimestampValid reports whether a unix timestamp is within the allowed skew.
func TimestampValid(timestamp int64) bool {
	return math.Abs(float64(time.Now().Unix()-timestamp)) <= MaxTimestampSkew
}

// ParseTimestamp parses the signature timestamp header.
func ParseTimestamp(raw string) (int64, error) {
	return strconv.ParseInt(raw, 10, 64)
}

// RandomToken returns a hex token with the given number of random bytes.
func RandomToken(bytes int) string {
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

// GenerateApiKey returns a new API key for a credential or site connection.
func GenerateApiKey() string { return "ak_" + RandomToken(20) }

// GenerateApiSecret returns a new API secret.
func GenerateApiSecret() string { return RandomToken(32) }
