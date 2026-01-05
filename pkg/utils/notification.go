package utils

import (
	"log"

	"github.com/hibiken/asynq"
)

// NotificationEnqueuer handles enqueueing notification tasks
type NotificationEnqueuer struct {
	client *asynq.Client
}

// NewNotificationEnqueuer creates a new notification enqueuer
func NewNotificationEnqueuer(redisAddr string) *NotificationEnqueuer {
	client := asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddr})
	return &NotificationEnqueuer{client: client}
}

// Enqueue enqueues a task
func (n *NotificationEnqueuer) Enqueue(task *asynq.Task) error {
	_, err := n.client.Enqueue(task)
	if err != nil {
		log.Printf("Failed to enqueue notification: %v", err)
	}
	return err
}

// Close closes the client connection
func (n *NotificationEnqueuer) Close() error {
	return n.client.Close()
}
