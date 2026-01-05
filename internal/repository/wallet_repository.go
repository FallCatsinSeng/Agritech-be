package repository

import (
	"agritech-backend/internal/entity"

	"gorm.io/gorm"
)

type WalletRepository struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) *WalletRepository {
	return &WalletRepository{db: db}
}

// FindOrCreateByUserID finds or creates a wallet for a user
func (r *WalletRepository) FindOrCreateByUserID(userID string) (*entity.Wallet, error) {
	var wallet entity.Wallet
	err := r.db.Where("user_id = ?", userID).FirstOrCreate(&wallet, entity.Wallet{
		UserID:  userID,
		Balance: 0,
	}).Error
	return &wallet, err
}

// UpdateBalance updates wallet balance (use within transaction)
func (r *WalletRepository) UpdateBalance(walletID string, amount float64, tx *gorm.DB) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.Model(&entity.Wallet{}).
		Where("id = ?", walletID).
		Update("balance", gorm.Expr("balance + ?", amount)).Error
}

// CreateTransaction creates a wallet transaction record (use within transaction)
func (r *WalletRepository) CreateTransaction(transaction *entity.WalletTransaction, tx *gorm.DB) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.Create(transaction).Error
}

// GetTransactionHistory retrieves transaction history with pagination
func (r *WalletRepository) GetTransactionHistory(walletID string, limit, offset int) ([]entity.WalletTransaction, error) {
	var transactions []entity.WalletTransaction
	err := r.db.Where("wallet_id = ?", walletID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&transactions).Error
	return transactions, err
}

// GetBalance retrieves current wallet balance
func (r *WalletRepository) GetBalance(walletID string) (float64, error) {
	var wallet entity.Wallet
	err := r.db.Where("id = ?", walletID).First(&wallet).Error
	return wallet.Balance, err
}
