package config

import (
	"log"
	"os"
	"strings"
)

type Config struct {
	// Database configuration
	DBHost     string
	DBUser     string
	DBPassword string
	DBName     string
	DBPort     string

	// S3 configuration
	S3Endpoint       string
	S3AccessKey      string
	S3SecretKey      string
	S3BucketPosts    string
	S3BucketComments string
}

func LoadConfig() Config {
	loadEnv(".env")

	cfg := Config{}

	if cfg.S3Endpoint == "minio:9000" || cfg.S3Endpoint == "http://minio:9000" {
		if _, err := os.Stat("/.dockerenv"); err != nil {
			cfg.S3Endpoint = "http://localhost:9000"
		} else {
			cfg.S3Endpoint = "http://minio:9000"
		}
	}

	return Config{
		// Database config
		DBHost:     GetEnv("DB_HOST"),
		DBUser:     GetEnv("DB_USER"),
		DBPassword: GetEnv("DB_PASSWORD"),
		DBName:     GetEnv("DB_NAME"),
		DBPort:     GetEnv("DB_PORT"),

		// S3 config
		S3Endpoint:       GetEnv("S3_ENDPOINT"),
		S3AccessKey:      GetEnv("S3_ACCESS_KEY"),
		S3SecretKey:      GetEnv("S3_SECRET_KEY"),
		S3BucketPosts:    GetEnv("S3_BUCKET_POSTS"),
		S3BucketComments: GetEnv("S3_BUCKET_COMMENTS"),
	}
}

func loadEnv(filename string) {
	file, err := os.ReadFile(filename)
	if err != nil {
		return
	}

	lines := strings.Split(string(file), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.Trim(strings.TrimSpace(parts[1]), `"`)
		_ = os.Setenv(key, val)
	}
}

func GetEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("Environment variable %s is required but not set", key)
	}
	return value
}
