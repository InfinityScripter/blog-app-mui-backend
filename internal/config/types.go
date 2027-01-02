// Package config reads the static configuration of the service.
package config

import (
	"github.com/InfinityScripter/blog-app-mui-backend/internal/entities"
)

// Environment is where the service runs.
type Environment string

// Environments with their own config_vars file.
const (
	EnvironmentLocal      Environment = "local"
	EnvironmentProduction Environment = "production"
	EnvironmentTestsuite  Environment = "testsuite"
)

// Config is the whole configuration. Comments for the keys are in config/config.yaml.
type Config struct {
	Environment   Environment            `yaml:"environment"`
	Logger        Logger                 `yaml:"logger"`
	HTTPServer    HTTPServer             `yaml:"http_server"`
	BlogDatabase  Database               `yaml:"blog_database"`
	DogsDatabase  Database               `yaml:"dogs_database"`
	Auth          Auth                   `yaml:"auth"`
	FlagsCacheTTL Duration               `yaml:"flags_cache_ttl"`
	Flags         map[entities.Flag]bool `yaml:"flags"`
	Mailer        Mailer                 `yaml:"mailer"`
	URLs          URLs                   `yaml:"urls"`
	Clients       Clients                `yaml:"clients"`
	Dogs          Dogs                   `yaml:"dogs"`
	Benchmarks    Benchmarks             `yaml:"benchmarks"`
	Finance       Finance                `yaml:"finance"`
}

// Logger configures zap.
type Logger struct {
	Level       string `yaml:"level"`
	Development bool   `yaml:"development"`
}

// HTTPServer configures the public port.
type HTTPServer struct {
	ListenAddress         string   `yaml:"listen_address"`
	ReadHeaderTimeout     Duration `yaml:"read_header_timeout"`
	WriteTimeout          Duration `yaml:"write_timeout"`
	ShutdownTimeout       Duration `yaml:"shutdown_timeout"`
	MaxBodyBytes          int64    `yaml:"max_body_bytes"`
	TrustedProxyHops      int      `yaml:"trusted_proxy_hops"`
	RateLimitsEnabled     bool     `yaml:"rate_limits_enabled"`
	SecureCookies         bool     `yaml:"secure_cookies"`
	CookieDomain          string   `yaml:"cookie_domain"`
	AllowedOrigins        []string `yaml:"allowed_origins"`
	AllowedOriginSuffixes []string `yaml:"allowed_origin_suffixes"`
}

// Database is one PostgreSQL database.
type Database struct {
	URL            string `yaml:"url"`
	MaxConnections int32  `yaml:"max_connections"`
}

// Auth has the secrets of sessions and of the news bot.
type Auth struct {
	JWTSecret   string   `yaml:"jwt_secret"`
	AccessTTL   Duration `yaml:"access_ttl"`
	RefreshTTL  Duration `yaml:"refresh_ttl"`
	BotAPIToken string   `yaml:"bot_api_token"`
	OwnerEmail  string   `yaml:"owner_email"`
}

// Mailer is the SMTP account.
type Mailer struct {
	Host       string `yaml:"host"`
	Port       int    `yaml:"port"`
	User       string `yaml:"user"`
	Password   string `yaml:"password"`
	RequireTLS bool   `yaml:"require_tls"`
}

// URLs are public addresses for links in letters and for redirects.
type URLs struct {
	Frontend string `yaml:"frontend"`
}

// Clients are remote services.
type Clients struct {
	OpenRouter  Client      `yaml:"openrouter"`
	DeepL       Client      `yaml:"deepl"`
	Unsplash    Client      `yaml:"unsplash"`
	OpenSearch  Client      `yaml:"opensearch"`
	BotControl  Client      `yaml:"bot_control"`
	GoogleOAuth OAuthClient `yaml:"google_oauth"`
	YandexOAuth OAuthClient `yaml:"yandex_oauth"`
	Telegram    Client      `yaml:"telegram"`
}

// Client is an address and a key. An empty key or address switches the feature off.
type Client struct {
	BaseURL string `yaml:"base_url"`
	APIKey  string `yaml:"api_key"`
}

// OAuthClient is a sign-in provider.
type OAuthClient struct {
	AuthorizeURL string `yaml:"authorize_url"`
	TokenURL     string `yaml:"token_url"`
	ProfileURL   string `yaml:"profile_url"`
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	RedirectURL  string `yaml:"redirect_url"`
}

// Dogs configures the booking site.
type Dogs struct {
	AdminPassword         string `yaml:"admin_password"`
	AdminSessionSecret    string `yaml:"admin_session_secret"`
	TelegramBotToken      string `yaml:"telegram_bot_token"`
	TelegramWebhookSecret string `yaml:"telegram_webhook_secret"`
	OwnerTelegramID       string `yaml:"owner_telegram_id"`
	SiteURL               string `yaml:"site_url"`
	Timezone              string `yaml:"timezone"`
	RemindersSecret       string `yaml:"reminders_secret"`
	RemindersEnabled      bool   `yaml:"reminders_enabled"`
	ContactText           string `yaml:"contact_text"`
	ContactPhone          string `yaml:"contact_phone"`
	ContactAddress        string `yaml:"contact_address"`
	ContactLandmark       string `yaml:"contact_landmark"`
	ContactMapsLink       string `yaml:"contact_maps_link"`
	VAPIDPublicKey        string `yaml:"vapid_public_key"`
	VAPIDPrivateKey       string `yaml:"vapid_private_key"`
	VAPIDSubject          string `yaml:"vapid_subject"`
}

// Benchmarks configures the measurements of language models.
type Benchmarks struct {
	RefreshEnabled        bool   `yaml:"refresh_enabled"`
	MeasurementsURL       string `yaml:"measurements_url"`
	OpenAIURL             string `yaml:"openai_url"`
	AnthropicURL          string `yaml:"anthropic_url"`
	GoogleURL             string `yaml:"google_url"`
	AnalysisURL           string `yaml:"analysis_url"`
	AnalysisAPIKey        string `yaml:"analysis_api_key"`
	AlertTelegramBotToken string `yaml:"alert_telegram_bot_token"`
	AlertTelegramChatID   string `yaml:"alert_telegram_chat_id"`
}

// Finance configures the ledger of the owner.
type Finance struct {
	PersonalRules string `yaml:"personal_rules"`
}
