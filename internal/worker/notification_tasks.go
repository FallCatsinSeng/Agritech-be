package worker

import (
	"encoding/json"

	"github.com/hibiken/asynq"
)

// Notification task types
const (
	TypeNotifyPriceDrop   = "notification:price_drop"
	TypeNotifyPoolFormed  = "notification:pool_formed"
	TypeNotifyOrderStatus = "notification:order_status"
)

// PriceDropPayload represents the payload for price drop notification
type PriceDropPayload struct {
	OrderID  string  `json:"order_id"`
	OldPrice float64 `json:"old_price"`
	NewPrice float64 `json:"new_price"`
}

// PoolFormedPayload represents the payload for pool formed notification
type PoolFormedPayload struct {
	PoolGroupID string   `json:"pool_group_id"`
	OrderIDs    []string `json:"order_ids"`
}

// OrderStatusPayload represents the payload for order status change notification
type OrderStatusPayload struct {
	OrderID string `json:"order_id"`
	Status  string `json:"status"`
}

// NewPriceDropTask creates a new price drop notification task
func NewPriceDropTask(orderID string, oldPrice, newPrice float64) (*asynq.Task, error) {
	payload, err := json.Marshal(PriceDropPayload{
		OrderID:  orderID,
		OldPrice: oldPrice,
		NewPrice: newPrice,
	})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeNotifyPriceDrop, payload), nil
}

// NewPoolFormedTask creates a new pool formed notification task
func NewPoolFormedTask(poolGroupID string, orderIDs []string) (*asynq.Task, error) {
	payload, err := json.Marshal(PoolFormedPayload{
		PoolGroupID: poolGroupID,
		OrderIDs:    orderIDs,
	})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeNotifyPoolFormed, payload), nil
}

// NewOrderStatusTask creates a new order status change notification task
func NewOrderStatusTask(orderID, status string) (*asynq.Task, error) {
	payload, err := json.Marshal(OrderStatusPayload{
		OrderID: orderID,
		Status:  status,
	})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeNotifyOrderStatus, payload), nil
}
