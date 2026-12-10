package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	shopv1 "github.com/HardCoreDevMachine/go-workspace-example/contracts/shop/v1"
	"github.com/HardCoreDevMachine/go-workspace-example/services/main/internal/catalog"
)

func main() {
	var event shopv1.InventoryAdjusted
	if err := json.NewDecoder(os.Stdin).Decode(&event); err != nil {
		log.Fatal(err)
	}

	view := catalog.NewStockView()
	if err := view.ApplyInventoryAdjusted(event); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("main service: %s has stock change %d\n", event.ProductID, view.Stock(event.ProductID))
}
