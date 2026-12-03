// Package integration implements upstream site connections, product mapping,
// procurement, reconciliation and downstream API credentials.
package integration

import (
	"errors"
	"strings"

	"gorm.io/gorm"

	"bomaos-admin-api-go/internal/config"
	"bomaos-admin-api-go/internal/model"
)

type Service struct {
	DB              *gorm.DB
	SecretKey       []byte
	CallbackBaseURL string
}

func New(cfg *config.Config, db *gorm.DB) *Service {
	if cfg == nil {
		return &Service{DB: db}
	}
	return &Service{
		DB:              db,
		SecretKey:       DeriveKey(cfg.App.IntegrationSecretKey, cfg.App.TokenKey),
		CallbackBaseURL: strings.TrimRight(cfg.App.IntegrationCallbackBaseURL, "/"),
	}
}

func (s *Service) available() error {
	if s == nil || s.DB == nil {
		return errors.New("integration service unavailable")
	}
	return nil
}

func (s *Service) GetConnection(id int) (*model.SiteConnection, error) {
	if err := s.available(); err != nil {
		return nil, err
	}
	var conn model.SiteConnection
	err := s.DB.Where("id = ? AND deleted = 0", id).Take(&conn).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &conn, nil
}

func (s *Service) GetConnectionByApiKey(apiKey string) (*model.SiteConnection, error) {
	if err := s.available(); err != nil {
		return nil, err
	}
	var conn model.SiteConnection
	err := s.DB.Where("api_key = ? AND deleted = 0", strings.TrimSpace(apiKey)).Take(&conn).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &conn, nil
}

func (s *Service) DecryptConnectionSecret(conn *model.SiteConnection) (string, error) {
	if conn == nil {
		return "", errors.New("connection is nil")
	}
	return DecryptSecret(s.SecretKey, conn.ApiSecret)
}

func (s *Service) EncryptSecret(plain string) (string, error) {
	return EncryptSecret(s.SecretKey, plain)
}

func (s *Service) DecryptSecret(cipher string) (string, error) {
	return DecryptSecret(s.SecretKey, cipher)
}

// OpenClient returns a signed protocol client for a connection.
func (s *Service) OpenClient(conn *model.SiteConnection) (*Client, error) {
	if conn == nil {
		return nil, errors.New("connection is nil")
	}
	secret, err := s.DecryptConnectionSecret(conn)
	if err != nil {
		return nil, err
	}
	return NewClient(conn.BaseUrl, conn.ApiKey, secret), nil
}

// CallbackURLFor returns the callback URL announced to one upstream site.
func (s *Service) CallbackURLFor(conn *model.SiteConnection) string {
	if conn == nil {
		return ""
	}
	return BuildCallbackURL(model.StringValue(conn.CallbackUrl), s.CallbackBaseURL)
}

func (s *Service) FindMappingByLocalProduct(localProductID int) (*model.ProductMapping, error) {
	if err := s.available(); err != nil {
		return nil, err
	}
	var mapping model.ProductMapping
	err := s.DB.Where("local_product_id = ? AND deleted = 0", localProductID).Take(&mapping).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &mapping, nil
}

func (s *Service) FindSkuMapping(productMappingID, localSkuID int) (*model.SkuMapping, error) {
	if err := s.available(); err != nil {
		return nil, err
	}
	var mapping model.SkuMapping
	err := s.DB.Where("product_mapping_id = ? AND local_sku_id = ? AND deleted = 0",
		productMappingID, localSkuID).Take(&mapping).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Compatibility for mapping rows created before local_sku_id existed.
		err = s.DB.Where("product_mapping_id = ? AND local_category_id = ? AND deleted = 0",
			productMappingID, localSkuID).Take(&mapping).Error
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &mapping, nil
}

// FindMappingForOrder resolves the upstream mapping and SKU mapping for an
// order's product/SKU. Both are nil for local products.
func (s *Service) FindMappingForOrder(productID, skuID int) (*model.ProductMapping, *model.SkuMapping, error) {
	mapping, err := s.FindMappingByLocalProduct(productID)
	if err != nil || mapping == nil {
		return nil, nil, err
	}
	skuMapping, err := s.FindSkuMapping(mapping.Id, skuID)
	if err != nil {
		return nil, nil, err
	}
	return mapping, skuMapping, nil
}

func (s *Service) GetCredentialByApiKey(apiKey string) (*model.ApiCredential, error) {
	if err := s.available(); err != nil {
		return nil, err
	}
	var credential model.ApiCredential
	err := s.DB.Where("api_key = ? AND deleted = 0", strings.TrimSpace(apiKey)).Take(&credential).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &credential, nil
}

func (s *Service) DecryptCredentialSecret(credential *model.ApiCredential) (string, error) {
	if credential == nil {
		return "", errors.New("credential is nil")
	}
	return DecryptSecret(s.SecretKey, credential.ApiSecret)
}
