package inventory

import (
	"errors"
	"testing"
)

func TestAdjustPublishesContractEvent(t *testing.T) {
	service := NewService(map[string]int{"coffee": 10})

	event, err := service.Adjust("event-1", "shop-42", "coffee", -2)
	if err != nil {
		t.Fatalf("Adjust() error = %v", err)
	}

	if event.EventID != "event-1" || event.ShopID != "shop-42" || event.ProductID != "coffee" || event.Delta != -2 {
		t.Fatalf("Adjust() event = %#v", event)
	}
	if got := service.Stock("coffee"); got != 8 {
		t.Fatalf("Stock(coffee) = %d, want 8", got)
	}
}

func TestAdjustRejectsNegativeInventory(t *testing.T) {
	service := NewService(map[string]int{"coffee": 1})

	_, err := service.Adjust("event-1", "shop-42", "coffee", -2)
	if !errors.Is(err, ErrInsufficient) {
		t.Fatalf("Adjust() error = %v, want ErrInsufficient", err)
	}
}
