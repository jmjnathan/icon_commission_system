package orderrequest

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin/binding"
	commissionDTO "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/commission"
	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/orderrequest"
	shared "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/admin"
	client "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/client"
	master "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/orderrequest"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/orderrequest"
	commissionUsecase "github.com/nathanchristiawan02/icon-commission-system-backend/internal/usecase/commission"
	"gorm.io/gorm"
)

type OrderRequestUsecase interface {
	Options() (*dto.Options, error)
	Build(req dto.SubmitRequest) (*entity.OrderRequest, error)
	Save(request *entity.OrderRequest) error
	GetAll() ([]entity.OrderRequest, error)
	CountNew() (int64, error)
	GetByID(id uint) (*dto.Detail, error)
	Accept(id uint, req commissionDTO.CommissionRequest, username string) (*entity.OrderRequest, error)
	Reject(id uint, reason, username string) error
	MarkContacted(id uint) error
	Delete(id uint) (*entity.OrderRequest, error)
}

type orderRequestUsecase struct {
	repo repository.OrderRequestRepository
	// Dibuat dari transaksinya, supaya pesanan dan status permintaan tersimpan
	// bersama atau tidak sama sekali.
	commissions func(tx *gorm.DB) commissionUsecase.CommissionUsecase
}

func NewOrderRequestUsecase(
	repo repository.OrderRequestRepository,
	commissions func(tx *gorm.DB) commissionUsecase.CommissionUsecase,
) OrderRequestUsecase {
	return &orderRequestUsecase{repo: repo, commissions: commissions}
}

func (u *orderRequestUsecase) Options() (*dto.Options, error) {
	masters, err := u.repo.Masters()
	if err != nil {
		return nil, err
	}
	options := &dto.Options{
		Subjects: []dto.Option{}, Sizes: []dto.SizeOption{},
		Materials: []dto.Option{}, Styles: []dto.Option{},
	}
	for _, m := range masters.Saints {
		options.Subjects = append(options.Subjects, dto.Option{ID: m.ID, Name: m.Name})
	}
	for _, m := range masters.Sizes {
		options.Sizes = append(options.Sizes, dto.SizeOption{
			Option: dto.Option{ID: m.ID, Name: m.Name}, Size: m.Size,
			GoldLeaf: m.GoldLeafPrice != nil, RaisedBorder: m.RaisedBorderPrice != nil,
			BackMotif: m.BackMotifPrice != nil,
		})
	}
	for _, m := range masters.Materials {
		options.Materials = append(options.Materials, dto.Option{ID: m.ID, Name: m.Name})
	}
	for _, m := range masters.Styles {
		options.Styles = append(options.Styles, dto.Option{ID: m.ID, Name: m.Name})
	}
	return options, nil
}

func (u *orderRequestUsecase) Build(req dto.SubmitRequest) (*entity.OrderRequest, error) {
	masters, err := u.repo.Masters()
	if err != nil {
		return nil, err
	}
	return buildRequest(req, masters, time.Now())
}

func (u *orderRequestUsecase) Save(request *entity.OrderRequest) error {
	return u.repo.Create(request)
}

func (u *orderRequestUsecase) GetAll() ([]entity.OrderRequest, error) {
	return u.repo.FindAll()
}

func (u *orderRequestUsecase) CountNew() (int64, error) {
	return u.repo.CountNew()
}

func (u *orderRequestUsecase) GetByID(id uint) (*dto.Detail, error) {
	request, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	clients, err := u.repo.Clients()
	if err != nil {
		return nil, err
	}
	detail := &dto.Detail{OrderRequest: *request}
	phone := NormalizePhone(request.Phone)
	for _, c := range clients {
		if NormalizePhone(c.Phone) == phone || NormalizePhone(c.AlternatePhone) == phone {
			detail.MatchedClientID = &c.ID
			break
		}
	}
	return detail, nil
}

// Accept membuat pesanan dari permintaan. ClientID 0 berarti client baru dari
// isian form.
func (u *orderRequestUsecase) Accept(id uint, req commissionDTO.CommissionRequest, username string) (*entity.OrderRequest, error) {
	err := u.repo.Accept(id, username, func(tx *gorm.DB, request *entity.OrderRequest) (uint, error) {
		if req.ClientID == 0 {
			newClient := &client.Client{
				Name: request.Name, Phone: request.Phone, Email: request.Email,
				Address: request.Address, City: request.City, Country: request.Country,
				BaseModel: shared.BaseModel{
					Status: "Active", CreatedUsername: username, UpdatedUsername: username,
				},
			}
			if err := tx.Create(newClient).Error; err != nil {
				return 0, fmt.Errorf("gagal membuat client: %w", err)
			}
			req.ClientID = newClient.ID
		}
		if err := fillSaints(tx, req.Items, username); err != nil {
			return 0, err
		}
		// Baru diperiksa di sini karena client_id dan saint_id wajib ada.
		if err := binding.Validator.ValidateStruct(&req); err != nil {
			return 0, err
		}
		order, err := u.commissions(tx).Create(req, username)
		if err != nil {
			return 0, err
		}
		return order.ID, nil
	})
	if err != nil {
		return nil, err
	}
	return u.repo.FindByID(id)
}

// fillSaints menambahkan tokoh yang belum ada ke Master Data. Nama yang sudah
// ada (besar kecil huruf diabaikan) dipakai lagi, tidak dibuat dobel.
func fillSaints(tx *gorm.DB, items []commissionDTO.CommissionItemRequest, username string) error {
	var saints []master.MasterSaints
	for i := range items {
		if items[i].SaintID != 0 {
			continue
		}
		name, err := saintName(items[i].SaintName)
		if err != nil {
			return err
		}
		if saints == nil {
			// Dua permintaan yang disimpan bersamaan bergantian di sini.
			if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext('master_saints'))").Error; err != nil {
				return err
			}
			if err := tx.Order("id").Find(&saints).Error; err != nil {
				return err
			}
		}
		if saint := findSaint(saints, name); saint != nil {
			items[i].SaintID = saint.ID
			continue
		}
		saint := master.MasterSaints{Name: name, BaseModel: shared.BaseModel{
			Status: "Active", CreatedUsername: username, UpdatedUsername: username,
		}}
		if err := tx.Create(&saint).Error; err != nil {
			return fmt.Errorf("gagal menambahkan tokoh: %w", err)
		}
		saints = append(saints, saint)
		items[i].SaintID = saint.ID
	}
	return nil
}

func (u *orderRequestUsecase) Reject(id uint, reason, username string) error {
	return u.repo.Reject(id, reason, username)
}

func (u *orderRequestUsecase) MarkContacted(id uint) error {
	return u.repo.MarkContacted(id)
}

func (u *orderRequestUsecase) Delete(id uint) (*entity.OrderRequest, error) {
	return u.repo.Delete(id)
}
