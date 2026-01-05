package worker

import (
	"agritech-backend/internal/repository"
	"agritech-backend/pkg/utils"
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/hibiken/asynq"
	"gorm.io/gorm"
)

type NotificationWorker struct {
	db        *gorm.DB
	orderRepo *repository.OrderRepository
}

func NewNotificationWorker(db *gorm.DB) *NotificationWorker {
	return &NotificationWorker{
		db:        db,
		orderRepo: repository.NewOrderRepository(db),
	}
}

// HandlePriceDrop processes price drop notifications
func (w *NotificationWorker) HandlePriceDrop(ctx context.Context, t *asynq.Task) error {
	var payload utils.PriceDropPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal price drop payload: %w", err)
	}

	// Get order details
	order, err := w.orderRepo.FindByID(payload.OrderID)
	if err != nil {
		return fmt.Errorf("failed to find order: %w", err)
	}

	// TODO: In production, send email/push notification
	// For MVP, just log to console
	discount := payload.OldPrice - payload.NewPrice
	percentageOff := (discount / payload.OldPrice) * 100

	log.Printf("💰 PRICE DROP NOTIFICATION")
	log.Printf("   Order ID: %s", order.ID)
	log.Printf("   User ID: %s", order.UserID)
	log.Printf("   Old Price: Rp %.2f", payload.OldPrice)
	log.Printf("   New Price: Rp %.2f", payload.NewPrice)
	log.Printf("   You Save: Rp %.2f (%.1f%% OFF!)", discount, percentageOff)
	log.Printf("   Message: Great news! Your order price has decreased because more people joined your pool!")

	return nil
}

// HandlePoolFormed processes pool formed notifications
func (w *NotificationWorker) HandlePoolFormed(ctx context.Context, t *asynq.Task) error {
	var payload utils.PoolFormedPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal pool formed payload: %w", err)
	}

	// TODO: In production, send email/push notification to all pool members
	// For MVP, just log to console
	log.Printf("🎉 POOL FORMED NOTIFICATION")
	log.Printf("   Pool Group ID: %s", payload.PoolGroupID)
	log.Printf("   Number of Orders: %d", len(payload.OrderIDs))
	log.Printf("   Order IDs: %v", payload.OrderIDs)
	log.Printf("   Message: Your pool has been formed! You can now proceed to payment.")

	// Notify each order owner
	for _, orderID := range payload.OrderIDs {
		order, err := w.orderRepo.FindByID(orderID)
		if err != nil {
			log.Printf("   ⚠️  Failed to find order %s: %v", orderID, err)
			continue
		}
		log.Printf("   📧 Notifying user %s for order %s", order.UserID, orderID)
	}

	return nil
}

// HandleOrderStatus processes order status change notifications
func (w *NotificationWorker) HandleOrderStatus(ctx context.Context, t *asynq.Task) error {
	var payload utils.OrderStatusPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal order status payload: %w", err)
	}

	// Get order details
	order, err := w.orderRepo.FindByID(payload.OrderID)
	if err != nil {
		return fmt.Errorf("failed to find order: %w", err)
	}

	// TODO: In production, send email/push notification
	// For MVP, just log to console
	log.Printf("📦 ORDER STATUS UPDATE")
	log.Printf("   Order ID: %s", order.ID)
	log.Printf("   User ID: %s", order.UserID)
	log.Printf("   New Status: %s", payload.Status)
	log.Printf("   Message: %s", getStatusMessage(payload.Status))

	return nil
}

func getStatusMessage(status string) string {
	messages := map[string]string{
		"WAITING_POOL":        "We're finding other orders to pool with yours for a better price!",
		"POOL_CONFIRMED":      "Your pool is ready! Please proceed to payment.",
		"POOL_TIMEOUT_SOLO":   "Pool timeout - your order has been upgraded to SOLO delivery.",
		"WAITING_PAYMENT":     "Please complete your payment.",
		"PAID_WAITING_HARVEST": "Payment received! Waiting for harvest.",
		"READY_TO_PICKUP":     "Your order is ready for pickup!",
		"DRIVER_ASSIGNED":     "A driver has been assigned to your order.",
		"IN_TRANSIT":          "Your order is on the way!",
		"DELIVERED":           "Your order has been delivered!",
		"COMPLETED":           "Order completed. Thank you!",
		"CANCELLED":           "Your order has been cancelled.",
		"DISPUTE":             "There's an issue with your order. Please contact support.",
	}

	if msg, ok := messages[status]; ok {
		return msg
	}
	return "Order status updated."
}
