package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Service holds common configuration shared by every microservice.
type Service struct {
	Name        string
	Environment string
	HTTPPort    int
	GRPCPort    int
	LogLevel    string
}

// Postgres holds PostgreSQL connection settings.
type Postgres struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
	SSLMode  string
}

// DSN returns a lib/pq-compatible connection string.
func (p Postgres) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		p.Host, p.Port, p.User, p.Password, p.Database, p.SSLMode,
	)
}

// Redis holds Redis connection settings.
type Redis struct {
	Addr     string
	Password string
	DB       int
}

// Kafka holds Kafka broker settings.
type Kafka struct {
	Brokers []string
}

// Temporal holds Temporal client settings.
type Temporal struct {
	HostPort  string
	Namespace string
}

// JWT holds JWT signing settings for access tokens.
type JWT struct {
	Secret    string
	Issuer    string
	AccessTTL time.Duration
}

// LoadService reads common service settings from the environment.
func LoadService(defaultName string) Service {
	return Service{
		Name:        getenv("SERVICE_NAME", defaultName),
		Environment: getenv("APP_ENV", "development"),
		HTTPPort:    getenvInt("HTTP_PORT", 8080),
		GRPCPort:    getenvInt("GRPC_PORT", 9090),
		LogLevel:    getenv("LOG_LEVEL", "info"),
	}
}

// LoadPostgres reads PostgreSQL settings from the environment.
func LoadPostgres() Postgres {
	return Postgres{
		Host:     getenv("POSTGRES_HOST", "localhost"),
		Port:     getenvInt("POSTGRES_PORT", 5432),
		User:     getenv("POSTGRES_USER", "openinsurance"),
		Password: getenv("POSTGRES_PASSWORD", "openinsurance"),
		Database: getenv("POSTGRES_DB", "openinsurance"),
		SSLMode:  getenv("POSTGRES_SSLMODE", "disable"),
	}
}

// LoadRedis reads Redis settings from the environment.
func LoadRedis() Redis {
	return Redis{
		Addr:     getenv("REDIS_ADDR", "localhost:6379"),
		Password: getenv("REDIS_PASSWORD", ""),
		DB:       getenvInt("REDIS_DB", 0),
	}
}

// LoadKafka reads Kafka settings from the environment.
func LoadKafka() Kafka {
	return Kafka{
		Brokers: []string{getenv("KAFKA_BROKERS", "localhost:9092")},
	}
}

// LoadTemporal reads Temporal settings from the environment.
func LoadTemporal() Temporal {
	return Temporal{
		HostPort:  getenv("TEMPORAL_HOST_PORT", "localhost:7233"),
		Namespace: getenv("TEMPORAL_NAMESPACE", "default"),
	}
}

// LoadJWT reads JWT settings from the environment.
func LoadJWT() JWT {
	return JWT{
		Secret:    getenv("JWT_SECRET", "dev-secret-change-me"),
		Issuer:    getenv("JWT_ISSUER", "open-insurance"),
		AccessTTL: getenvDuration("JWT_ACCESS_TTL", time.Hour),
	}
}

func getenvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		d, err := time.ParseDuration(v)
		if err == nil {
			return d
		}
	}
	return fallback
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			return n
		}
	}
	return fallback
}
