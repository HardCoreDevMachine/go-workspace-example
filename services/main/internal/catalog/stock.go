package catalog

import (
	"errors"

	shopv1 "github.com/HardCoreDevMachine/go-workspace-example/contracts/shop/v1"
)

var ErrInvalidEvent = errors.New("event ID and product ID are required")

// StockView is the main service's local view of availability.
type StockView struct {
	stock   map[string]int
	applied map[string]struct{}
}

func NewStockView() *StockView {
	return &StockView{
		stock:   make(map[string]int),
		applied: make(map[string]struct{}),
	}
}

// ApplyInventoryAdjusted is idempotent: duplicate events do not alter the view twice.
func (v *StockView) ApplyInventoryAdjusted(event shopv1.InventoryAdjusted) error {
	if event.EventID == "" || event.ProductID == "" {
		return ErrInvalidEvent
	}

	if _, alreadyApplied := v.applied[event.EventID]; alreadyApplied {
		return nil
	}

	v.stock[event.ProductID] += event.Delta
	v.applied[event.EventID] = struct{}{}
	return nil
}

func (v *StockView) Stock(productID string) int {
	return v.stock[productID]
}
