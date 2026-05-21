package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	Server   ServerConfig   `json:"server"`
	Database DatabaseConfig `json:"database"`
	SMTP     SMTPConfig     `json:"smtp"`
	Admin    AdminConfig    `json:"admin"`
}

type ServerConfig struct {
	Host string `json:"host"`
	Port string `json:"port"`
}

type DatabaseConfig struct {
	Path string `json:"path"`
}

type SMTPConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	From     string `json:"from"`
}

type AdminConfig struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Load загружает конфигурацию из файла
func Load(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return DefaultConfig(), nil
	}
	defer file.Close()

	var cfg Config
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// DefaultConfig возвращает конфигурацию по умолчанию
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Host: "0.0.0.0",
			Port: "3333",
		},
		Database: DatabaseConfig{
			Path: "./phishmind.db",
		},
		SMTP: SMTPConfig{
			Host:     "localhost",
			Port:     1025,
			Username: "",
			Password: "",
			From:     "noreply@phishmind.local",
		},
		Admin: AdminConfig{
			Username: "admin",
			Password: "phishmind123",
		},
	}
}

// Save сохраняет конфигурацию в файл
func (c *Config) Save(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(c)
}
