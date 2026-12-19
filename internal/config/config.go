package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type Config struct {
	Broker         string `json:"broker"`
	Port           uint   `json:"port"`
	ClientIDPrefix string `json:"clientIdPrefix"`
	Topic          string `json:"topic"`
	UseSSL         bool   `json:"useSSL"`
	Username       string `json:"username"`
	Password       string `json:"password"`
}

func findConfigFile() (string, error) {
	if _, err := os.Stat("config.json"); err == nil {
		return "config.json", nil
	} else if _, err := os.Stat("/etc/sieve-extprogram-mqtt/config.json"); err == nil {
		return "/etc/sieve-extprogram-mqtt/config.json", nil
	} else {
		return "", fmt.Errorf("can't find the credentials file in current directory or at /etc/sieve-extprogram-mqtt/config.json")
	}
}

func LoadConfig() (*Config, error) {
	configFilePath, err := findConfigFile()
	if err != nil {
		return nil, err
	}
	configFile, err := os.Open(configFilePath)
	if err != nil {
		return nil, err
	}
	defer configFile.Close()
	confFileContent, err := io.ReadAll(configFile)
	if err != nil {
		return nil, err
	}

	config := Config{}
	if err := json.Unmarshal(confFileContent, &config); err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", configFilePath, err)
	}

	return &config, nil
}
