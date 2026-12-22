package withdrawal

import (
	"errors"
	"math"
	"strings"
	"time"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/cashflow/withdrawal"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/cashflow/withdrawal"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/cashflow/withdrawal"
)

type WithdrawalUsecase interface {
	GetAll() ([]entity.OwnerWithdrawal, error)
	GetByID(id uint) (*entity.OwnerWithdrawal, error)
	Summary(period string, excludeID uint) (*dto.Summary, error)
	Create(req dto.WithdrawalRequest, username string) (*entity.OwnerWithdrawal, error)
	Update(id uint, req dto.WithdrawalRequest, username string) (*entity.OwnerWithdrawal, error)
	Delete(id uint) error
}

type withdrawalUsecase struct {
	repo repository.WithdrawalRepository
}

func NewWithdrawalUsecase(repo repository.WithdrawalRepository) WithdrawalUsecase {
	return &withdrawalUsecase{repo: repo}
}

func (u *withdrawalUsecase) GetAll() ([]entity.OwnerWithdrawal, error) {
	return u.repo.FindAll()
}

func (u *withdrawalUsecase) GetByID(id uint) (*entity.OwnerWithdrawal, error) {
	return u.repo.FindByID(id)
}

func (u *withdrawalUsecase) Summary(period string, excludeID uint) (*dto.Summary, error) {
	if err := checkPeriod(period); err != nil {
		return nil, err
	}
	return u.repo.Summary(period, excludeID)
}

func (u *withdrawalUsecase) Create(req dto.WithdrawalRequest, username string) (*entity.OwnerWithdrawal, error) {
	item := &entity.OwnerWithdrawal{}
	item.Status = "Active"
	item.CreatedUsername = username
	return u.save(item, req, username)
}

func (u *withdrawalUsecase) Update(id uint, req dto.WithdrawalRequest, username string) (*entity.OwnerWithdrawal, error) {
	item, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return u.save(item, req, username)
}

func (u *withdrawalUsecase) Delete(id uint) error {
	return u.repo.Delete(id)
}

func (u *withdrawalUsecase) save(item *entity.OwnerWithdrawal, req dto.WithdrawalRequest, username string) (*entity.OwnerWithdrawal, error) {
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, errors.New("tanggal transfer tidak valid")
	}
	if err := checkPeriod(req.Period); err != nil {
		return nil, err
	}

	item.Date = date
	item.Period = req.Period
	item.Amount = math.Round(req.Amount)
	item.FromBank = strings.TrimSpace(req.FromBank)
	item.FromNumber = strings.TrimSpace(req.FromNumber)
	item.FromHolder = strings.TrimSpace(req.FromHolder)
	item.ToBank = strings.TrimSpace(req.ToBank)
	item.ToNumber = strings.TrimSpace(req.ToNumber)
	item.ToHolder = strings.TrimSpace(req.ToHolder)
	item.ReferenceNo = strings.TrimSpace(req.ReferenceNo)
	item.Notes = strings.TrimSpace(req.Notes)
	item.ProofURLs = req.ProofURLs
	if item.ProofURLs == nil {
		item.ProofURLs = []string{}
	}
	item.UpdatedUsername = username

	if item.Amount <= 0 {
		return nil, errors.New("jumlah transfer minimal Rp 1")
	}
	if item.FromBank == "" || item.ToBank == "" || item.ToNumber == "" || item.ToHolder == "" {
		return nil, errors.New("rekening asal dan rekening tujuan wajib diisi")
	}

	err = u.repo.Save(item, func(position *dto.Summary) error {
		if item.Amount > position.Balance {
			return errors.New("saldo kas tidak cukup untuk penarikan ini")
		}
		item.PeriodIncome = position.Income
		item.PeriodExpense = position.Expense
		item.WithdrawnEarlier = position.Withdrawn
		return nil
	})
	if err != nil {
		return nil, err
	}
	return item, nil
}

func checkPeriod(period string) error {
	if _, err := time.Parse("2006-01", period); err != nil {
		return errors.New("bulan laba tidak valid")
	}
	return nil
}
