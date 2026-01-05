package usecase

import (
	"agritech-backend/internal/entity"
	"agritech-backend/internal/repository"
	"agritech-backend/pkg/utils"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type WalletService struct {
	db         *gorm.DB
	walletRepo *repository.WalletRepository
	orderRepo  *repository.OrderRepository
	notifier   *utils.NotificationEnqueuer
}

func NewWalletService(db *gorm.DB, notifier *utils.NotificationEnqueuer) *WalletService {
	return &WalletService{
		db:         db,
		walletRepo: repository.NewWalletRepository(db),
		orderRepo:  repository.NewOrderRepository(db),
		notifier:   notifier,
	}
}

// TopUp adds funds to user's wallet
func (s *WalletService) TopUp(userID string, amount float64) (*entity.Wallet, error) {
	if amount <= 0 {
		return nil, errors.New("top-up amount must be greater than 0")
	}

	// Get or create wallet
	wallet, err := s.walletRepo.FindOrCreateByUserID(userID)
	if err != nil {
		return nil, err
	}

	// Use transaction to update balance and create transaction record
	err = s.db.Transaction(func(tx *gorm.DB) error {
		// Update balance
		if err := s.walletRepo.UpdateBalance(wallet.ID, amount, tx); err != nil {
			return err
		}

		// Create transaction record
		transaction := &entity.WalletTransaction{
			WalletID:  wallet.ID,
			Type:      entity.TrxTopUp,
			Amount:    amount,
			Reference: fmt.Sprintf("TOP_UP_%s", wallet.ID),
		}
		if err := s.walletRepo.CreateTransaction(transaction, tx); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Fetch updated wallet
	return s.walletRepo.FindOrCreateByUserID(userID)
}

// DeductForOrder deducts amount from wallet for order payment
func (s *WalletService) DeductForOrder(userID string, orderID string) error {
	// Get wallet
	wallet, err := s.walletRepo.FindOrCreateByUserID(userID)
	if err != nil {
		return err
	}

	// Get order
	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		return errors.New("order not found")
	}

	// Verify ownership
	if order.UserID != userID {
		return errors.New("you don't own this order")
	}

	// Check status
	if order.Status != entity.StatusPoolConfirmed && order.Status != entity.StatusWaitingPayment {
		return errors.New("order is not ready for payment")
	}

	// Check balance
	if wallet.Balance < order.GrandTotal {
		return fmt.Errorf("insufficient balance. Required: %.2f, Available: %.2f", order.GrandTotal, wallet.Balance)
	}

	// Use transaction to deduct balance, create transaction record, and update order status
	err = s.db.Transaction(func(tx *gorm.DB) error {
		// Deduct balance
		if err := s.walletRepo.UpdateBalance(wallet.ID, -order.GrandTotal, tx); err != nil {
			return err
		}

		// Create transaction record
		transaction := &entity.WalletTransaction{
			WalletID:  wallet.ID,
			Type:      entity.TrxPayment,
			Amount:    -order.GrandTotal,
			Reference: fmt.Sprintf("ORDER_%s", orderID),
		}
		if err := s.walletRepo.CreateTransaction(transaction, tx); err != nil {
			return err
		}

		// Update order status to PAID
		order.Status = entity.StatusPaid
		if err := tx.Save(order).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return err
	}

	// 📦 NOTIFICATION: Order paid successfully
	task, err := utils.NewOrderStatusTask(orderID, entity.StatusPaid)
	if err == nil && s.notifier != nil {
		s.notifier.Enqueue(task)
	}

	return nil
}

// ProcessRefund refunds amount to wallet for cancelled order
func (s *WalletService) ProcessRefund(orderID string) error {
	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		return errors.New("order not found")
	}

	// Get wallet
	wallet, err := s.walletRepo.FindOrCreateByUserID(order.UserID)
	if err != nil {
		return err
	}

	// Use transaction to refund balance and create transaction record
	err = s.db.Transaction(func(tx *gorm.DB) error {
		// Add refund to balance
		if err := s.walletRepo.UpdateBalance(wallet.ID, order.GrandTotal, tx); err != nil {
			return err
		}

		// Create transaction record
		transaction := &entity.WalletTransaction{
			WalletID:  wallet.ID,
			Type:      entity.TrxRefund,
			Amount:    order.GrandTotal,
			Reference: fmt.Sprintf("REFUND_ORDER_%s", orderID),
		}
		if err := s.walletRepo.CreateTransaction(transaction, tx); err != nil {
			return err
		}

		return nil
	})

	return err
}

// GetBalance retrieves user's wallet balance
func (s *WalletService) GetBalance(userID string) (float64, error) {
	wallet, err := s.walletRepo.FindOrCreateByUserID(userID)
	if err != nil {
		return 0, err
	}
	return wallet.Balance, nil
}

// GetTransactionHistory retrieves user's transaction history
func (s *WalletService) GetTransactionHistory(userID string, limit, offset int) ([]entity.WalletTransaction, error) {
	wallet, err := s.walletRepo.FindOrCreateByUserID(userID)
	if err != nil {
		return nil, err
	}
	return s.walletRepo.GetTransactionHistory(wallet.ID, limit, offset)
}
