package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	internal "github.com/nottherealjoe/sieve-extprogram-mqtt/internal"
)

func findConfigFile() (string, error) {
	if _, err := os.Stat("config.json"); err == nil {
		return "config.json", nil
	} else if _, err := os.Stat("/etc/sieve-extprogram-mqtt/config.json"); err == nil {
		return "/etc/sieve-extprogram-mqtt/config.json", nil
	} else {
		return "", fmt.Errorf("can't find the credentials file in current directory or at /etc/sieve-extprogram-mqtt/config.json")
	}
}

func main() {
	configFilePath, err := findConfigFile()
	if err != nil {
		panic(err)
	}
	configFile, err := os.Open(configFilePath)
	if err != nil {
		panic(err)
	}
	defer configFile.Close()
	confFileContent, err := io.ReadAll(configFile)
	if err != nil {
		panic(err)
	}

	config := internal.Config{}
	if err := json.Unmarshal(confFileContent, &config); err != nil {
		panic(fmt.Errorf("failed to parse %s: %w", configFilePath, err))
	}

	client, err := internal.MQTTSetup(config)
	if err != nil {
		panic(err)
	}

	email, err := internal.ReadEmail(os.Stdin)
	if err != nil {
		panic(err)
	}
	payload, err := json.Marshal(email)
	if err != nil {
		panic(err)
	}

	if err := internal.MQTTPublish(*client, config.Topic, payload); err != nil {
		panic(err)
	}
}
