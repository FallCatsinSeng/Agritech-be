package main

import (
	"agritech-backend/internal/config"
	"agritech-backend/internal/worker"
	"agritech-backend/pkg/utils"
	"log"
	"time"

	"github.com/hibiken/asynq"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// Redis connection
	redisAddr := "localhost:6379" // From docker-compose

	// Create Asynq client for scheduling
	client := asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddr})
	defer client.Close()

	// Create server
	srv := asynq.NewServer(
		asynq.RedisClientOpt{Addr: redisAddr},
		asynq.Config{
			Concurrency: 10,
		},
	)

	// Register task handlers
	// Create notification enqueuer for workers
	notifier := utils.NewNotificationEnqueuer(redisAddr)
	
	poolWorker := worker.NewPoolWorker(cfg.DB, notifier)
	notificationWorker := worker.NewNotificationWorker(cfg.DB)
	
	mux := asynq.NewServeMux()
	
	// Pool tasks
	mux.HandleFunc(worker.TaskPoolTimeout, poolWorker.HandlePoolTimeout)
	
	// Notification tasks
	mux.HandleFunc(utils.TypeNotifyPriceDrop, notificationWorker.HandlePriceDrop)
	mux.HandleFunc(utils.TypeNotifyPoolFormed, notificationWorker.HandlePoolFormed)
	mux.HandleFunc(utils.TypeNotifyOrderStatus, notificationWorker.HandleOrderStatus)

	// Schedule periodic tasks
	go func() {
		scheduler := asynq.NewScheduler(
			asynq.RedisClientOpt{Addr: redisAddr},
			nil,
		)

		// Run pool timeout check every hour
		_, err := scheduler.Register(
			"@every 1h",
			func() (*asynq.Task, error) {
				return worker.NewPoolTimeoutTask()
			},
		)
		if err != nil {
			log.Fatal("Failed to register scheduled task:", err)
		}

		log.Println("⏲️  Scheduler started (pool timeout check every 1 hour)")
		log.Println("📧 Notification handlers registered")
		if err := scheduler.Run(); err != nil {
			log.Fatal("Scheduler failed:", err)
		}
	}()

	// Enqueue initial task (run immediately)
	task, _ := worker.NewPoolTimeoutTask()
	client.Enqueue(task, asynq.Queue("default"), asynq.ProcessIn(5*time.Second))

	log.Println("🔧 Asynq worker server started")
	if err := srv.Run(mux); err != nil {
		log.Fatal("Worker server failed:", err)
	}
}
