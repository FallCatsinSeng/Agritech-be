package worker

import (
	"agritech-backend/internal/repository"
	"agritech-backend/internal/usecase"
	"agritech-backend/pkg/utils"
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/hibiken/asynq"
	"gorm.io/gorm"
)

const (
	TaskPoolTimeout = "pool:timeout"
)

type PoolWorker struct {
	db          *gorm.DB
	orderRepo   *repository.OrderRepository
	poolManager *usecase.PoolManager
}

func NewPoolWorker(db *gorm.DB, notifier *utils.NotificationEnqueuer) *PoolWorker {
	return &PoolWorker{
		db:          db,
		orderRepo:   repository.NewOrderRepository(db),
		poolManager: usecase.NewPoolManager(db, notifier),
	}
}

// HandlePoolTimeout processes pool timeout check
func (w *PoolWorker) HandlePoolTimeout(ctx context.Context, t *asynq.Task) error {
	log.Println("⏰ Running pool timeout check...")

	// Run timeout check
	err := w.poolManager.CheckPoolTimeout()
	if err != nil {
		return fmt.Errorf("pool timeout check failed: %w", err)
	}

	log.Println("✅ Pool timeout check completed")
	return nil
}

// NewPoolTimeoutTask creates a new timeout check task
func NewPoolTimeoutTask() (*asynq.Task, error) {
	payload, err := json.Marshal(map[string]interface{}{
		"timestamp": "now",
	})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TaskPoolTimeout, payload), nil
}
