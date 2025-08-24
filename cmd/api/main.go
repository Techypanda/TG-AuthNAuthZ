package main

import (
	"fmt"

	"techytechster.com/gamesauthnauthz/internal/api"
)

func main() {
	apiInstance, err := api.New()
	if err != nil {
		fmt.Printf("failed to create api instance: %s", err.Error())
	}
	if err := apiInstance.Serve(); err != nil {
		fmt.Printf("failed to start api instance: %s", err.Error())
		return
	}
	apiInstance.Close()
}
