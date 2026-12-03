// Package config loads configuration from environment variables, optionally
// seeded from a .env file. Process environment always wins over the file.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	Mail     MailConfig
	App      AppConfig
	Reseller ResellerConfig
	IndexNow IndexNowConfig
	Log      LogConfig
}

type ServerConfig struct {
	Port int
	Mode string
}

type DatabaseConfig struct {
	Host            string
	Port            int
	Name            string
	Username        string
	Password        string
	Charset         string
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime int
	AutoMigrate     bool
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type MailConfig struct {
	Host     string
	Port     int
	Username string
	Password string
}

type AppConfig struct {
	TokenKey         string
	TokenExpireTime  int64
	TokenRefreshTime int
	OrderTokenKey    string
	OrderTokenExpire int64
	DefaultTenantID  int

	UploadLocation int
	UploadUUIDName bool
	ThumbnailSize  int
	UploadBaseDir  string
	FileBaseURL    string
	OpenOfficeHome string

	TrustProxyHeaders bool
	FileMaxUploadMB   int
	ImageMaxUploadMB  int
	ImageMaxDimension int
	ImageMaxPixels    int64
	UploadAllowSVG    bool

	AdminInitPassword string

	// IntegrationSecretKey encrypts upstream API secrets stored in
	// sys_site_connection / sys_api_credential. Empty falls back to a SHA-256
	// derivation of TokenKey.
	IntegrationSecretKey string
	// IntegrationCallbackBaseURL is the public API origin used to build the
	// callback URL sent to upstream sites, e.g. https://api.example.com.
	IntegrationCallbackBaseURL string
}

// IndexNowConfig controls the batch IndexNow submission worker. The secret must
// match the storefront's NUXT_INDEXNOW_SECRET.
type IndexNowConfig struct {
	// StorefrontURL is the internal Nuxt origin, e.g. http://127.0.0.1:3000.
	StorefrontURL string
	// Secret is sent as x-indexnow-secret to the storefront submit endpoint.
	Secret string
	// RequestTimeoutSeconds bounds each per-domain submission.
	RequestTimeoutSeconds int
	// PollSeconds is how often the scheduler checks whether a run is due.
	PollSeconds int
}

// ResellerConfig controls the white-label reseller storefront.
type ResellerConfig struct {
	Enabled bool
	// SelfApplyEnabled allows members to submit a reseller application.
	SelfApplyEnabled bool
	// SubdomainBase is appended to admin-assigned reseller subdomains.
	SubdomainBase string
	// MainHosts are platform hosts that must never be accepted as reseller
	// domains. Used to reject custom-domain conflicts.
	MainHosts []string
	// SettlementConfirmDays delays profit availability; 0 credits immediately.
	SettlementConfirmDays int
}

type LogConfig struct {
	Level string
}

func Load(envFile string) (*Config, error) {
	fileValues := map[string]string{}
	if strings.TrimSpace(envFile) != "" {
		values, err := godotenv.Read(envFile)
		if err != nil {
			if !os.IsNotExist(err) {
				return nil, fmt.Errorf("read env file: %w", err)
			}
		} else {
			fileValues = values
		}
	}
	get := func(key string, fallback string) string {
		if value, ok := os.LookupEnv(key); ok {
			return value
		}
		if value, ok := fileValues[key]; ok {
			return value
		}
		return fallback
	}
	getInt := func(key string, fallback int) (int, error) {
		raw := strings.TrimSpace(get(key, ""))
		if raw == "" {
			return fallback, nil
		}
		value, err := strconv.Atoi(raw)
		if err != nil {
			return 0, fmt.Errorf("%s must be an integer: %w", key, err)
		}
		return value, nil
	}
	getInt64 := func(key string, fallback int64) (int64, error) {
		raw := strings.TrimSpace(get(key, ""))
		if raw == "" {
			return fallback, nil
		}
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("%s must be an integer: %w", key, err)
		}
		return value, nil
	}
	getBool := func(key string, fallback bool) (bool, error) {
		raw := strings.TrimSpace(get(key, ""))
		if raw == "" {
			return fallback, nil
		}
		value, err := strconv.ParseBool(raw)
		if err != nil {
			return false, fmt.Errorf("%s must be a boolean: %w", key, err)
		}
		return value, nil
	}

	var cfg Config
	var err error
	cfg.Server.Port, err = getInt("SERVER_PORT", 8081)
	if err != nil {
		return nil, err
	}
	cfg.Server.Mode = get("SERVER_MODE", "release")

	cfg.Database.Host = get("DB_HOST", "127.0.0.1")
	cfg.Database.Port, err = getInt("DB_PORT", 3306)
	if err != nil {
		return nil, err
	}
	cfg.Database.Name = get("DB_NAME", "")
	cfg.Database.Username = get("DB_USERNAME", "root")
	cfg.Database.Password = get("DB_PASSWORD", "")
	cfg.Database.Charset = get("DB_CHARSET", "utf8mb4")
	cfg.Database.MaxIdleConns, err = getInt("DB_MAX_IDLE_CONNS", 5)
	if err != nil {
		return nil, err
	}
	cfg.Database.MaxOpenConns, err = getInt("DB_MAX_OPEN_CONNS", 20)
	if err != nil {
		return nil, err
	}
	cfg.Database.ConnMaxLifetime, err = getInt("DB_CONN_MAX_LIFETIME", 1800)
	if err != nil {
		return nil, err
	}
	cfg.Database.AutoMigrate, err = getBool("DB_AUTO_MIGRATE", false)
	if err != nil {
		return nil, err
	}

	cfg.Redis.Addr = get("REDIS_ADDR", "127.0.0.1:6379")
	cfg.Redis.Password = get("REDIS_PASSWORD", "")
	cfg.Redis.DB, err = getInt("REDIS_DB", 0)
	if err != nil {
		return nil, err
	}

	cfg.Mail.Host = get("MAIL_HOST", "smtp.qq.com")
	cfg.Mail.Port, err = getInt("MAIL_PORT", 465)
	if err != nil {
		return nil, err
	}
	cfg.Mail.Username = get("MAIL_USERNAME", "")
	cfg.Mail.Password = get("MAIL_PASSWORD", "")

	cfg.App.TokenKey = get("TOKEN_KEY", "")
	cfg.App.OrderTokenKey = get("ORDER_TOKEN_KEY", "")
	cfg.App.TokenExpireTime, err = getInt64("TOKEN_EXPIRE_TIME", 86400)
	if err != nil {
		return nil, err
	}
	cfg.App.TokenRefreshTime, err = getInt("TOKEN_REFRESH_TIME", 30)
	if err != nil {
		return nil, err
	}
	cfg.App.OrderTokenExpire, err = getInt64("ORDER_TOKEN_EXPIRE", 2592000)
	if err != nil {
		return nil, err
	}
	cfg.App.DefaultTenantID, err = getInt("DEFAULT_TENANT_ID", 2)
	if err != nil {
		return nil, err
	}
	cfg.App.UploadLocation, err = getInt("UPLOAD_LOCATION", 0)
	if err != nil {
		return nil, err
	}
	cfg.App.UploadUUIDName, err = getBool("UPLOAD_UUID_NAME", true)
	if err != nil {
		return nil, err
	}
	cfg.App.ThumbnailSize, err = getInt("THUMBNAIL_SIZE", 60)
	if err != nil {
		return nil, err
	}
	cfg.App.UploadBaseDir = get("UPLOAD_BASE_DIR", ".")
	cfg.App.FileBaseURL = get("FILE_BASE_URL", "")
	cfg.App.OpenOfficeHome = get("OPEN_OFFICE_HOME", "")
	cfg.App.TrustProxyHeaders, err = getBool("TRUST_PROXY_HEADERS", false)
	if err != nil {
		return nil, err
	}
	cfg.App.FileMaxUploadMB, err = getInt("FILE_MAX_UPLOAD_MB", 4096)
	if err != nil {
		return nil, err
	}
	if cfg.App.FileMaxUploadMB <= 0 {
		cfg.App.FileMaxUploadMB = 4096
	}
	cfg.App.ImageMaxUploadMB, err = getInt("IMAGE_MAX_UPLOAD_MB", 20)
	if err != nil {
		return nil, err
	}
	cfg.App.ImageMaxDimension, err = getInt("IMAGE_MAX_DIMENSION", 8192)
	if err != nil {
		return nil, err
	}
	cfg.App.ImageMaxPixels, err = getInt64("IMAGE_MAX_PIXELS", 25_000_000)
	if err != nil {
		return nil, err
	}
	cfg.App.UploadAllowSVG, err = getBool("UPLOAD_ALLOW_SVG", true)
	if err != nil {
		return nil, err
	}
	cfg.App.AdminInitPassword = get("ADMIN_INIT_PASSWORD", "")
	cfg.App.IntegrationSecretKey = get("INTEGRATION_SECRET_KEY", "")
	cfg.App.IntegrationCallbackBaseURL = strings.TrimRight(
		strings.TrimSpace(get("INTEGRATION_CALLBACK_BASE_URL", "")), "/")
	cfg.Log.Level = get("LOG_LEVEL", "info")

	cfg.Reseller.Enabled, err = getBool("RESELLER_ENABLED", true)
	if err != nil {
		return nil, err
	}
	cfg.Reseller.SelfApplyEnabled, err = getBool("RESELLER_SELF_APPLY_ENABLED", true)
	if err != nil {
		return nil, err
	}
	cfg.Reseller.SubdomainBase = strings.TrimSpace(get("RESELLER_SUBDOMAIN_BASE", ""))
	for _, host := range strings.Split(get("RESELLER_MAIN_HOSTS", ""), ",") {
		if host = strings.TrimSpace(host); host != "" {
			cfg.Reseller.MainHosts = append(cfg.Reseller.MainHosts, host)
		}
	}
	cfg.Reseller.SettlementConfirmDays, err = getInt("RESELLER_SETTLEMENT_CONFIRM_DAYS", 0)
	if err != nil {
		return nil, err
	}

	storefrontURL := strings.TrimSpace(get("INDEXNOW_STOREFRONT_URL", ""))
	if storefrontURL == "" {
		storefrontURL = "http://127.0.0.1:3000"
	}
	cfg.IndexNow.StorefrontURL = strings.TrimRight(storefrontURL, "/")
	cfg.IndexNow.Secret = strings.TrimSpace(get("INDEXNOW_SECRET", ""))
	cfg.IndexNow.RequestTimeoutSeconds, err = getInt("INDEXNOW_REQUEST_TIMEOUT_SECONDS", 60)
	if err != nil {
		return nil, err
	}
	cfg.IndexNow.PollSeconds, err = getInt("INDEXNOW_POLL_SECONDS", 60)
	if err != nil {
		return nil, err
	}

	var missing []string
	if strings.TrimSpace(cfg.Database.Name) == "" {
		missing = append(missing, "DB_NAME")
	}
	if strings.TrimSpace(cfg.App.TokenKey) == "" {
		missing = append(missing, "TOKEN_KEY")
	}
	if strings.TrimSpace(cfg.App.OrderTokenKey) == "" {
		missing = append(missing, "ORDER_TOKEN_KEY")
	}
	if len(missing) > 0 {
		return nil, errors.New("missing required environment variables: " + strings.Join(missing, ", "))
	}
	return &cfg, nil
}

// Location is the application timezone, fixed to Asia/Shanghai like the Java
// spring.jackson.time-zone setting.
func Location() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.FixedZone("CST", 8*3600)
	}
	return loc
}
