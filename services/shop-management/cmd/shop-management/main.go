package main

import (
	"encoding/json"
	"log"
	"os"

	"github.com/HardCoreDevMachine/go-workspace-example/services/shop-management/internal/inventory"
)

func main() {
	service := inventory.NewService(map[string]int{"coffee": 10})
	event, err := service.Adjust("event-1", "shop-42", "coffee", -2)
	if err != nil {
		log.Fatal(err)
	}

	if err := json.NewEncoder(os.Stdout).Encode(event); err != nil {
		log.Fatal(err)
	}
}
