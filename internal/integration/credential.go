package integration

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/model"
)

// AuthenticateCredential validates an API key and returns the credential and
// its member. Only approved, active credentials of active members pass.
func (s *Service) AuthenticateCredential(apiKey string) (*model.ApiCredential, *model.Member, error) {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, nil, errors.New("missing api key")
	}
	credential, err := s.GetCredentialByApiKey(apiKey)
	if err != nil {
		return nil, nil, err
	}
	if credential == nil {
		return nil, nil, errors.New("invalid api key")
	}
	if credential.Status != CredentialStatusApproved || model.IntValue(credential.IsActive) != 1 {
		return nil, nil, errors.New("credential is not active")
	}
	var member model.Member
	if err := s.DB.Where("id = ? AND deleted = 0 AND state = 0", credential.MemberId).Take(&member).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, errors.New("member is not active")
		}
		return nil, nil, err
	}
	// Throttle the last-used write to once per minute to avoid a write on every
	// signed request.
	if credential.LastUsedAt == nil || time.Since(credential.LastUsedAt.Time) > time.Minute {
		_ = s.DB.Table("sys_api_credential").Where("id = ?", credential.Id).
			Update("last_used_at", model.Now()).Error
	}
	return credential, &member, nil
}

// AuthenticateCallbackConnection validates a site-connection API key for the
// upstream callback endpoint.
func (s *Service) AuthenticateCallbackConnection(apiKey string) (*model.SiteConnection, error) {
	conn, err := s.GetConnectionByApiKey(apiKey)
	if err != nil {
		return nil, err
	}
	if conn == nil || conn.Status != ConnectionStatusActive {
		return nil, errors.New("invalid api key")
	}
	return conn, nil
}

// NewCredentialKeys returns a fresh key/secret pair.
func NewCredentialKeys() (apiKey, apiSecret string) {
	return GenerateApiKey(), GenerateApiSecret()
}
