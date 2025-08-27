package mysql

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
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

	// Load .env file
	err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env file")
    }

	// Set default values if env variables are not set
	return &Config{
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "school"), //name of database in use:: use database school;
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3307"),
		SSLMode:    getEnv("DB_SSLMODE", "disable"),
	}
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
