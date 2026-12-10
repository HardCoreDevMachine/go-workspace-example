package inventory

import (
	"errors"

	shopv1 "github.com/HardCoreDevMachine/go-workspace-example/contracts/shop/v1"
)

var (
	ErrInvalidEvent = errors.New("event ID, shop ID, and product ID are required")
	ErrInsufficient = errors.New("inventory cannot become negative")
)

// Service owns the shop-management service's inventory state.
type Service struct {
	stock map[string]int
}

func NewService(stock map[string]int) *Service {
	return &Service{stock: stock}
}

// Adjust changes local inventory and returns the event for a transport adapter to publish.
func (s *Service) Adjust(eventID, shopID, productID string, delta int) (shopv1.InventoryAdjusted, error) {
	if eventID == "" || shopID == "" || productID == "" {
		return shopv1.InventoryAdjusted{}, ErrInvalidEvent
	}

	if s.stock[productID]+delta < 0 {
		return shopv1.InventoryAdjusted{}, ErrInsufficient
	}

	s.stock[productID] += delta
	return shopv1.InventoryAdjusted{
		EventID:   eventID,
		ShopID:    shopID,
		ProductID: productID,
		Delta:     delta,
	}, nil
}

func (s *Service) Stock(productID string) int {
	return s.stock[productID]
}
