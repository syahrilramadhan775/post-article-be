package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	AppEnvironment   string
	HTTPPort         string
	DatabaseDriver   string
	DatabaseHost     string
	DatabasePort     string
	DatabaseName     string
	DatabaseUser     string
	DatabasePassword string
	DatabaseSSLMode  string
}

// LoadConfig loads .env when present, then resolves environment variables.
// Existing process environment variables always take precedence over .env.
func LoadConfig() Config {
	loadEnvironmentFile()

	databaseDriver := strings.ToLower(getEnvironment("DB_DRIVER", "mysql"))
	defaultDatabasePort := map[string]string{
		"mysql":      "1501",
		"mariadb":    "1502",
		"postgres":   "1500",
		"postgresql": "1500",
	}[databaseDriver]
	if defaultDatabasePort == "" {
		defaultDatabasePort = "1501"
	}

	return Config{
		AppEnvironment:   getEnvironment("APP_ENV", "development"),
		HTTPPort:         getEnvironment("HTTP_PORT", "8080"),
		DatabaseDriver:   databaseDriver,
		DatabaseHost:     getEnvironment("DB_HOST", "127.0.0.1"),
		DatabasePort:     getEnvironment("DB_PORT", defaultDatabasePort),
		DatabaseName:     getEnvironment("DB_NAME", "article"),
		DatabaseUser:     getEnvironment("DB_USER", "article_user"),
		DatabasePassword: getEnvironment("DB_PASSWORD", "article_password"),
		DatabaseSSLMode:  getEnvironment("DB_SSLMODE", "disable"),
	}
}

func (config Config) BuildDatabaseDSN() (string, error) {
	switch config.DatabaseDriver {
	case "mysql", "mariadb":
		return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=UTC", config.DatabaseUser, config.DatabasePassword, config.DatabaseHost, config.DatabasePort, config.DatabaseName), nil
	case "postgres", "postgresql":
		return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC", config.DatabaseHost, config.DatabaseUser, config.DatabasePassword, config.DatabaseName, config.DatabasePort, config.DatabaseSSLMode), nil
	default:
		return "", fmt.Errorf("unsupported DB_DRIVER %q; use mysql, mariadb, or postgres", config.DatabaseDriver)
	}
}

func loadEnvironmentFile() {
	workingDirectory, directoryError := os.Getwd()
	if directoryError != nil {
		return
	}

	for directory := workingDirectory; ; directory = filepath.Dir(directory) {
		environmentFilePath := filepath.Join(directory, ".env")
		if _, fileError := os.Stat(environmentFilePath); fileError == nil {
			readEnvironmentFile(environmentFilePath)
			return
		}
		parentDirectory := filepath.Dir(directory)
		if parentDirectory == directory {
			return
		}
	}
}

func readEnvironmentFile(environmentFilePath string) {
	environmentFile, openError := os.Open(environmentFilePath)
	if openError != nil {
		return
	}
	defer environmentFile.Close()

	scanner := bufio.NewScanner(environmentFile)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, foundSeparator := strings.Cut(line, "=")
		if !foundSeparator {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, "\"'")
		if key != "" {
			if _, exists := os.LookupEnv(key); !exists {
				_ = os.Setenv(key, value)
			}
		}
	}
}

func getEnvironment(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
