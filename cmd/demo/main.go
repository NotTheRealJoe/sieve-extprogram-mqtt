package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/nottherealjoe/sieve-extprogram-mqtt/internal"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Printf("Usage: %s <input email file> <output json file>\n", os.Args[0])
		os.Exit(1)
	}

	input, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}

	email, err := internal.ReadEmail(input)
	if err != nil {
		panic(err)
	}

	json, err := json.Marshal(email)
	if err != nil {
		panic(err)
	}

	os.WriteFile(os.Args[2], json, 0644)
}
