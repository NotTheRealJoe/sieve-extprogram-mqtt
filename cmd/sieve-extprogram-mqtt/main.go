package main

import (
	"encoding/json"
	"os"

	internal "github.com/nottherealjoe/sieve-extprogram-mqtt/internal"
	"github.com/nottherealjoe/sieve-extprogram-mqtt/internal/config"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		panic(err)
	}

	client, err := internal.MQTTSetup(*cfg)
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

	if err := internal.MQTTPublish(*client, cfg.Topic, payload); err != nil {
		panic(err)
	}
}
