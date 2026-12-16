package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/antoniomarfa/hexatools/api/utils"
)

type Async struct {
	Run      bool
	Interval utils.Duration
}

type Config struct {
	// set in flags
	Version     string
	Environment string
	Port        int
	Database    string
	DSN         string
	// set in json config files
	config
}

type config struct {
	PostgresMigrationsDir string
	JWTSecret             string
	Timeout               utils.Duration
	Async                 Async

	// B2 Configuration
	B2KeyID       string
	B2Application string
	B2Bucket      string
	B2Region      string
	B2Endpoint    string // Endpoint S3-compatible para subir (ej: https://s3.us-east-005.backblazeb2.com)
	B2PublicURL   string // URL pública Friendly para descargar (ej: https://f005.backblazeb2.com/file/<bucket>)
	B2S3PublicURL string // URL pública S3 para descargar (ej: https://<bucket>.s3.us-east-005.backblazeb2.com)
	B2UploadsPath string // Subdirectorio de templates en el bucket (ej: uploads)

	AsposeClientID     string
	AsposeClientSecret string
	FlowAPIURL         string

	// SMTP Configuration
	SMTPHost     string
	SMTPPort     string
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string

	// Resend Configuration
	ResendAPIKey string
	ResendFrom   string

	//gds apikey
	ApikeyDuffel       string
	CORSAllowedOrigins []string
}

// ReadConfig from the project´s JSON config files.
// Default values are specified in the default configuration file, config/config.json
// and can be overrided with values specified in the environment configuration files, config/config.{env}.json.
func ReadConfig(version, env string, port int, database, dsn string) (Config, error) {
	var c Config
	c.Version = version
	c.Environment = env
	c.Port = port
	c.Database = database
	c.DSN = dsn
	// Asignar manualmente los valores a los campos del struct 'config'

	var cfg config
	/*
		configPath := "./config"

		if err := utils.LoadJSON(path.Join(configPath, "config.json"), &cfg); err != nil {
			return c, fmt.Errorf("error parsing configuration, %s", err)
		}

		if err := utils.LoadJSON(path.Join(configPath, "config.local.json"), &cfg); err != nil {
			//		if err := utils.LoadJSON(path.Join(configPath, "config."+env+".json"), &cfg); err != nil {
			return c, fmt.Errorf("error parsing environment configuration, %s", err)
		}
	*/
	configJson := `{
		"Address": "http://localhost",
		"PostgresMigrationsDir": "infrastructure/postgres/migrations",
		"JWTSecret": "CTeemck6Gg",
		"Timeout": "5s",
		"Async": {
			"Run": true,
			"Interval": "2m"
		}
	}`

	configlocaljson := `{
    "Timeout": "2m"
    }`

	if err := utils.ViewJSON(configJson, &cfg); err != nil {
		return c, fmt.Errorf("error parsing configuration, %s", err)
	}

	if err := utils.ViewJSON(configlocaljson, &cfg); err != nil {
		//		if err := utils.LoadJSON(path.Join(configPath, "config."+env+".json"), &cfg); err != nil {
		return c, fmt.Errorf("error parsing environment configuration, %s", err)
	}

	// Asignar la configuración cargada al campo config
	c.config = cfg

	c.config.B2KeyID = os.Getenv("B2_KEY_ID")
	c.config.B2Application = os.Getenv("B2_APPLICATION_KEY")
	c.config.B2Bucket = os.Getenv("B2_BUCKET")
	c.config.B2Region = os.Getenv("B2_REGION")
	c.config.B2Endpoint = os.Getenv("B2_ENDPOINT")
	c.config.B2PublicURL = os.Getenv("B2_PUBLIC_URL")
	c.config.B2S3PublicURL = os.Getenv("B2_S3_PUBLIC_URL")
	c.config.AsposeClientID = os.Getenv("ASPOSE_CLIENT_ID")
	c.config.AsposeClientSecret = os.Getenv("ASPOSE_CLIENT_SECRET")
	c.config.FlowAPIURL = os.Getenv("FLOW_API_URL")
	if c.config.FlowAPIURL == "" {
		c.config.FlowAPIURL = "https://sandbox.flow.cl/api"
	}

	// SMTP Configuration
	c.config.SMTPHost = os.Getenv("SMTP_HOST")
	c.config.SMTPPort = os.Getenv("SMTP_PORT")
	if c.config.SMTPPort == "" {
		c.config.SMTPPort = "587"
	}
	c.config.SMTPUser = os.Getenv("SMTP_USER")
	c.config.SMTPPassword = os.Getenv("SMTP_PASSWORD")
	c.config.SMTPFrom = os.Getenv("SMTP_FROM")

	// Resend Configuration (soporta PI_KEY_RESEND, API_KEY_RESEND, RESEND_API_KEY)
	resendKey := os.Getenv("PI_KEY_RESEND")
	if resendKey == "" {
		resendKey = os.Getenv("API_KEY_RESEND")
	}
	if resendKey == "" {
		resendKey = os.Getenv("RESEND_API_KEY")
	}
	c.config.ResendAPIKey = resendKey
	c.config.ResendFrom = os.Getenv("RESEND_FROM")
	if c.config.ResendFrom == "" {
		c.config.ResendFrom = "TourManager <no-reply@tourmanager.cl>"
	}

	c.config.ApikeyDuffel = os.Getenv("API_KEY_DUFFEL")
	//	c.config.B2UploadsPath = os.Getenv("B2_UPLOADS_PATH")
	c.config.CORSAllowedOrigins = parseCORSAllowedOrigins(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if len(c.config.CORSAllowedOrigins) == 0 {
		// Fallback seguro para producción si CORS_ALLOWED_ORIGINS no está definida en el entorno.
		c.config.CORSAllowedOrigins = []string{
			"https://*.tourmanager.cl",
			"https://tourmanager.cl",
		}
	}
	return c, nil
}

func parseCORSAllowedOrigins(raw string) []string {
	cleanedRaw := strings.TrimSpace(raw)
	cleanedRaw = strings.Trim(cleanedRaw, `"'`)
	if cleanedRaw == "" {
		return nil
	}

	parts := strings.Split(cleanedRaw, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		origin := strings.TrimSpace(part)
		origin = strings.Trim(origin, `"'`)
		if origin != "" {
			origins = append(origins, origin)
		}
	}
	return origins
}
