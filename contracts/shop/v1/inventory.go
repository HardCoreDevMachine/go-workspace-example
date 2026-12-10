// Package shopv1 defines stable messages published by shop-management.
package shopv1

// InventoryAdjusted reports a stock change for one product in one shop.
type InventoryAdjusted struct {
	EventID   string
	ShopID    string
	ProductID string
	Delta     int
}
