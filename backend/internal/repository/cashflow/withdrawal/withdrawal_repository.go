package withdrawal

import (
	"fmt"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/cashflow/withdrawal"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/cashflow/withdrawal"
	"gorm.io/gorm"
)

type WithdrawalRepository interface {
	FindAll() ([]entity.OwnerWithdrawal, error)
	FindByID(id uint) (*entity.OwnerWithdrawal, error)
	Summary(period string, excludeID uint) (*dto.Summary, error)
	// Save menghitung posisi kas dan menyimpan dalam satu transaksi. check
	// menerima posisi tanpa penarikan ini dan boleh menolaknya.
	Save(item *entity.OwnerWithdrawal, check func(*dto.Summary) error) error
	Delete(id uint) error
}

type withdrawalRepository struct {
	db *gorm.DB
}

func NewWithdrawalRepository(db *gorm.DB) WithdrawalRepository {
	return &withdrawalRepository{db: db}
}

func (r *withdrawalRepository) FindAll() ([]entity.OwnerWithdrawal, error) {
	var items []entity.OwnerWithdrawal
	err := r.db.Order("date desc, id desc").Find(&items).Error
	return items, err
}

func (r *withdrawalRepository) FindByID(id uint) (*entity.OwnerWithdrawal, error) {
	var item entity.OwnerWithdrawal
	if err := r.db.First(&item, id).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *withdrawalRepository) Summary(period string, excludeID uint) (*dto.Summary, error) {
	return summary(r.db, period, excludeID)
}

// Bulan dihitung menurut waktu Indonesia, sama dengan Laporan Keuangan.
func summary(db *gorm.DB, period string, excludeID uint) (*dto.Summary, error) {
	var result dto.Summary
	err := db.Raw(`
		SELECT
			COALESCE((SELECT SUM(amount) FROM commission_payments
				WHERE to_char(paid_at AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM') = @period), 0) AS income,
			COALESCE((SELECT SUM(amount) FROM cash_outs
				WHERE to_char(date AT TIME ZONE 'Asia/Jakarta', 'YYYY-MM') = @period), 0) AS expense,
			COALESCE((SELECT SUM(amount) FROM owner_withdrawals
				WHERE period = @period AND id <> @exclude), 0) AS withdrawn,
			COALESCE((SELECT SUM(amount) FROM commission_payments), 0)
				- COALESCE((SELECT SUM(amount) FROM cash_outs), 0)
				- COALESCE((SELECT SUM(amount) FROM owner_withdrawals WHERE id <> @exclude), 0) AS balance`,
		map[string]any{"period": period, "exclude": excludeID},
	).Scan(&result).Error
	result.Period = period
	result.Profit = result.Income - result.Expense
	result.Available = result.Profit - result.Withdrawn
	return &result, err
}

func (r *withdrawalRepository) Save(item *entity.OwnerWithdrawal, check func(*dto.Summary) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Dua penarikan bersamaan tidak boleh memakai saldo yang sama.
		if err := tx.Exec("LOCK TABLE owner_withdrawals IN SHARE ROW EXCLUSIVE MODE").Error; err != nil {
			return err
		}
		position, err := summary(tx, item.Period, item.ID)
		if err != nil {
			return err
		}
		if err := check(position); err != nil {
			return err
		}
		if err := tx.Save(item).Error; err != nil {
			return err
		}
		if item.DocumentNo != "" {
			return nil
		}
		item.DocumentNo = fmt.Sprintf("PL-%05d", item.ID)
		return tx.Model(item).Update("document_no", item.DocumentNo).Error
	})
}

func (r *withdrawalRepository) Delete(id uint) error {
	result := r.db.Delete(&entity.OwnerWithdrawal{}, id)
	if result.Error == nil && result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}
