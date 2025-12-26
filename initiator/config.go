package initiator

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Database DatabaseConfig
	Server   ServerConfig
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type ServerConfig struct {
	Port string
}

func LoadConfig() (*Config, error) {
	// Load .env file if it exists (optional, won't error if missing)
	_ = godotenv.Load()

	host := getEnv("DB_HOST", "localhost")

	// Default SSL mode: require for remote hosts, disable for localhost
	defaultSSLMode := "disable"
	if host != "localhost" && host != "127.0.0.1" {
		defaultSSLMode = "require"
	}

	dbConfig := DatabaseConfig{
		Host:     host,
		Port:     getEnv("DB_PORT", "5432"),
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", ""),
		DBName:   getEnv("DB_NAME", "readydish"),
		SSLMode:  getEnv("DB_SSLMODE", defaultSSLMode),
	}

	serverConfig := ServerConfig{
		Port: getEnv("SERVER_PORT", "8080"),
	}

	config := &Config{
		Database: dbConfig,
		Server:   serverConfig,
	}

	// Validate required fields
	if config.Database.Password == "" {
		return nil, fmt.Errorf("DB_PASSWORD is required")
	}
	if config.Database.DBName == "" {
		return nil, fmt.Errorf("DB_NAME is required")
	}

	return config, nil
}

func (c *DatabaseConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
