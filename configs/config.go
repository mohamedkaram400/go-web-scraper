package configs

import "os"

type Config struct {
	AppPort		string	
}

func LoadData() *Config {
	return &Config{
		AppPort: getOrDefault("APP_PORT", "7000"),
	}
}
func getOrDefault(key string, defaultPort string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultPort
}