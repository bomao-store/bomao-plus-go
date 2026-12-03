package payment

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"strings"
	"unicode"
)

// Alipay EasySDK signs with SHA256withRSA (RSA2). The Java SDK expects the
// private/public keys as bare base64 PKCS#8/X.509 DER; PEM input is accepted
// here as a convenience because Go configuration commonly stores PEM.

func rsa2Sign(content, privateKey string) (string, error) {
	key, err := parseRSAPrivateKey(privateKey)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256([]byte(content))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		return "", fmt.Errorf("payment: alipay sign: %w", err)
	}
	return base64.StdEncoding.EncodeToString(signature), nil
}

func rsa2Verify(content, signature, publicKey string) (bool, error) {
	key, err := parseRSAPublicKey(publicKey)
	if err != nil {
		return false, err
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(signature))
	if err != nil {
		return false, fmt.Errorf("payment: alipay signature is not valid base64: %w", err)
	}
	digest := sha256.Sum256([]byte(content))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], decoded); err != nil {
		return false, nil
	}
	return true, nil
}

func parseRSAPrivateKey(raw string) (*rsa.PrivateKey, error) {
	der, block, err := decodeKeyMaterial(raw)
	if err != nil {
		return nil, fmt.Errorf("payment: alipay private_key: %w", err)
	}
	if block != nil {
		switch {
		case strings.Contains(block.Type, "PRIVATE KEY") && !strings.Contains(block.Type, "RSA PRIVATE KEY"):
			if key, err := x509.ParsePKCS8PrivateKey(der); err == nil {
				rsaKey, ok := key.(*rsa.PrivateKey)
				if !ok {
					return nil, fmt.Errorf("payment: alipay private_key is not RSA")
				}
				return rsaKey, nil
			}
		case strings.Contains(block.Type, "RSA PRIVATE KEY"):
			if key, err := x509.ParsePKCS1PrivateKey(der); err == nil {
				return key, nil
			}
		}
	}
	if key, err := x509.ParsePKCS8PrivateKey(der); err == nil {
		rsaKey, ok := key.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("payment: alipay private_key is not RSA")
		}
		return rsaKey, nil
	}
	if key, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return key, nil
	}
	return nil, fmt.Errorf("payment: alipay private_key is neither PKCS#8 nor PKCS#1")
}

func parseRSAPublicKey(raw string) (*rsa.PublicKey, error) {
	der, block, err := decodeKeyMaterial(raw)
	if err != nil {
		return nil, fmt.Errorf("payment: alipay_public_key: %w", err)
	}
	if block != nil && strings.Contains(block.Type, "RSA PUBLIC KEY") {
		if key, err := x509.ParsePKCS1PublicKey(der); err == nil {
			return key, nil
		}
	}
	if key, err := x509.ParsePKIXPublicKey(der); err == nil {
		rsaKey, ok := key.(*rsa.PublicKey)
		if !ok {
			return nil, fmt.Errorf("payment: alipay_public_key is not RSA")
		}
		return rsaKey, nil
	}
	if key, err := x509.ParsePKCS1PublicKey(der); err == nil {
		return key, nil
	}
	return nil, fmt.Errorf("payment: alipay_public_key is neither X.509 nor PKCS#1")
}

// decodeKeyMaterial accepts PEM or bare base64 (with optional whitespace).
func decodeKeyMaterial(raw string) ([]byte, *pem.Block, error) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return nil, nil, fmt.Errorf("empty key")
	}
	if strings.Contains(text, "-----BEGIN") {
		block, _ := pem.Decode([]byte(text))
		if block == nil {
			return nil, nil, fmt.Errorf("invalid PEM")
		}
		return block.Bytes, block, nil
	}
	cleaned := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, text)
	if der, err := base64.StdEncoding.DecodeString(cleaned); err == nil {
		return der, nil, nil
	}
	if der, err := base64.RawStdEncoding.DecodeString(cleaned); err == nil {
		return der, nil, nil
	}
	return nil, nil, fmt.Errorf("invalid base64")
}
