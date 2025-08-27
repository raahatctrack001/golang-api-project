package postgres

import (
	"fmt"
	"os"
)

type Config struct {
	DBUser     string
	DBPassword string
	DBName     string
	DBHost     string
	DBPort     string
	SSLMode    string
}

// LoadConfig reads env variables (good for enterprise setup)
func LoadConfig() *Config {
	return &Config{
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", "Password"),
		DBName:     getEnv("DB_NAME", "mydb"),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3307"),
		SSLMode:    getEnv("DB_SSLMODE", "disable"),
	}
}

//postgres connection string
func (c *Config) GetPostgresDBURL() string {
	return fmt.Sprintf("mysql://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName, c.SSLMode,
	)
}

//maria db connection string
func (c *Config) GetMariaDBURL() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName,
	)
}


// Helper for default values
func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}
