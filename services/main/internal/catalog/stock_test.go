package catalog

import (
	"testing"

	shopv1 "github.com/HardCoreDevMachine/go-workspace-example/contracts/shop/v1"
)

func TestApplyInventoryAdjustedIsIdempotent(t *testing.T) {
	view := NewStockView()
	event := shopv1.InventoryAdjusted{
		EventID:   "event-1",
		ShopID:    "shop-42",
		ProductID: "coffee",
		Delta:     -2,
	}

	for range 2 {
		if err := view.ApplyInventoryAdjusted(event); err != nil {
			t.Fatalf("ApplyInventoryAdjusted() error = %v", err)
		}
	}

	if got := view.Stock("coffee"); got != -2 {
		t.Fatalf("Stock(coffee) = %d, want -2", got)
	}
}
