package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds server configuration.
type Config struct {
	// Port is the HTTP server listen port.
	Port int

	// AdminToken is the static token for Bearer auth.
	// When running in-cluster it is loaded from a K8s Secret;
	// for local dev it can be set via the ADMIN_TOKEN env var.
	AdminToken string

	// Namespace is the Kubernetes namespace where the platform
	// resources (Secrets, ProviderConfigs, etc.) live.
	Namespace string

	// AdminTokenSecretName is the K8s Secret name that holds the admin token.
	AdminTokenSecretName string

	// AdminTokenSecretKey is the key inside the Secret.
	AdminTokenSecretKey string

	// CatalogFilePath overrides the embedded catalog models.yaml.
	CatalogFilePath string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() Config {
	port := 8080
	if v := os.Getenv("PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			port = p
		}
	}

	namespace := envOrDefault("NAMESPACE", "dot-inference-plane")
	secretName := envOrDefault("ADMIN_TOKEN_SECRET", "admin-token")
	secretKey := envOrDefault("ADMIN_TOKEN_SECRET_KEY", "token")
	adminToken := os.Getenv("ADMIN_TOKEN") // may be empty; loaded from Secret later

	catalogFilePath := os.Getenv("CATALOG_FILE_PATH")

	return Config{
		Port:                 port,
		AdminToken:           adminToken,
		Namespace:            namespace,
		AdminTokenSecretName: secretName,
		AdminTokenSecretKey:  secretKey,
		CatalogFilePath:      catalogFilePath,
	}
}

// Addr returns the listen address string (e.g. ":8080").
func (c Config) Addr() string {
	return fmt.Sprintf(":%d", c.Port)
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
