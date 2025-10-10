package event

import (
	"time"

	"github.com/google/uuid"
)

// DomainEvent is the base interface for all domain events
type DomainEvent interface {
	EventID() string
	EventType() string
	OccurredAt() time.Time
	AggregateID() string
}

// BaseEvent provides common fields for all events
type BaseEvent struct {
	ID          string    `json:"event_id"`
	Type        string    `json:"event_type"`
	Occurred    time.Time `json:"occurred_at"`
	AggregateId string    `json:"aggregate_id"`
}

func (e BaseEvent) EventID() string       { return e.ID }
func (e BaseEvent) EventType() string     { return e.Type }
func (e BaseEvent) OccurredAt() time.Time { return e.Occurred }
func (e BaseEvent) AggregateID() string   { return e.AggregateId }

// Product Domain Events

// ProductCreatedEvent is published when a product is created
type ProductCreatedEvent struct {
	BaseEvent
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Currency    string  `json:"currency"`
	Category    string  `json:"category"`
	Stock       int     `json:"stock"`
}

// NewProductCreatedEvent creates a new ProductCreatedEvent
func NewProductCreatedEvent(productID, name, description, category string, price float64, currency string, stock int) *ProductCreatedEvent {
	return &ProductCreatedEvent{
		BaseEvent: BaseEvent{
			ID:          uuid.New().String(),
			Type:        "product.created",
			Occurred:    time.Now(),
			AggregateId: productID,
		},
		Name:        name,
		Description: description,
		Price:       price,
		Currency:    currency,
		Category:    category,
		Stock:       stock,
	}
}

// ProductPriceUpdatedEvent is published when product price changes
type ProductPriceUpdatedEvent struct {
	BaseEvent
	OldPrice float64 `json:"old_price"`
	NewPrice float64 `json:"new_price"`
	Currency string  `json:"currency"`
}

// NewProductPriceUpdatedEvent creates a new ProductPriceUpdatedEvent
func NewProductPriceUpdatedEvent(productID string, oldPrice, newPrice float64, currency string) *ProductPriceUpdatedEvent {
	return &ProductPriceUpdatedEvent{
		BaseEvent: BaseEvent{
			ID:          uuid.New().String(),
			Type:        "product.price_updated",
			Occurred:    time.Now(),
			AggregateId: productID,
		},
		OldPrice: oldPrice,
		NewPrice: newPrice,
		Currency: currency,
	}
}

// ProductStockUpdatedEvent is published when stock changes
type ProductStockUpdatedEvent struct {
	BaseEvent
	OldStock int `json:"old_stock"`
	NewStock int `json:"new_stock"`
	Change   int `json:"change"`
}

// NewProductStockUpdatedEvent creates a new ProductStockUpdatedEvent
func NewProductStockUpdatedEvent(productID string, oldStock, newStock, change int) *ProductStockUpdatedEvent {
	return &ProductStockUpdatedEvent{
		BaseEvent: BaseEvent{
			ID:          uuid.New().String(),
			Type:        "product.stock_updated",
			Occurred:    time.Now(),
			AggregateId: productID,
		},
		OldStock: oldStock,
		NewStock: newStock,
		Change:   change,
	}
}

// ProductDeactivatedEvent is published when product is deactivated
type ProductDeactivatedEvent struct {
	BaseEvent
	Reason string `json:"reason,omitempty"`
}

// NewProductDeactivatedEvent creates a new ProductDeactivatedEvent
func NewProductDeactivatedEvent(productID, reason string) *ProductDeactivatedEvent {
	return &ProductDeactivatedEvent{
		BaseEvent: BaseEvent{
			ID:          uuid.New().String(),
			Type:        "product.deactivated",
			Occurred:    time.Now(),
			AggregateId: productID,
		},
		Reason: reason,
	}
}
