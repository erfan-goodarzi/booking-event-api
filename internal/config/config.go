package config

import (
	"fmt"
	"log"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type Config struct {
	App       AppConfig `koanf:"app"`
	DB        DBConfig  `koanf:"db"`
	JWTSecret string    `koanf:"jwt_secret"`
}

type DBConfig struct {
	Host     string `koanf:"host"`
	Port     string `koanf:"port"`
	User     string `koanf:"user"`
	Password string `koanf:"password"`
	Name     string `koanf:"name"`
}

type AppConfig struct {
	Env  string `koanf:"env"`
	Port string `koanf:"port"`
}

var localConfig *Config = nil

func Load() *Config {
	if localConfig != nil {
		return localConfig
	}

	k := koanf.New(".")
	if err := k.Load(file.Provider("config.yaml"), yaml.Parser()); err != nil {
		log.Fatalf("read config.yaml (run the app from the project root): %v", err)
	}

	var config Config
	if err := k.Unmarshal("", &config); err != nil {
		log.Fatalf("parse config.yaml: %v", err)
	}

	if config.JWTSecret == "" {
		log.Fatal("jwt_secret is missing from config.yaml")
	}

	localConfig = &config

	return &config
}

func (c *DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		c.Host,
		c.User,
		c.Password,
		c.Name,
		c.Port,
	)
}
