package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
	"strings"
)

type Config struct {
	Foo      string
	LogLevel LogLevel
}

const (
	LevelInfo  LogLevel = "INFO"
	LevelDebug LogLevel = "DEBUG"
	LevelError LogLevel = "ERROR"
)

type LogLevel string

var cfg *Config

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
}

func NewConfig() *Config {
	if cfg == nil {
		cfg = &Config{
			Foo:      getOrDefault("FOO", "default"),
			LogLevel: getLogLevel(),
		}
	}
	return cfg
}

func getOrDefault(name string, defaultValue ...string) string {
	value := os.Getenv(name)
	if value == "" && len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return value
}

func getLogLevel() LogLevel {
	level := strings.ToUpper(getOrDefault("LOG_LEVEL", string(LevelInfo)))
	switch LogLevel(level) {
	case LevelInfo, LevelDebug, LevelError:
		return LogLevel(level)
	default:
		log.Fatalf("Invalid LOG_LEVEL: %s", level)
		return ""
	}
}
