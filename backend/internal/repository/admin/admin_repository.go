package repository

import (
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/admin"
	"gorm.io/gorm"
)

type AdminRepository interface {
	FindAll() ([]entity.Admin, error)
	FindByID(id uint) (*entity.Admin, error)
	FindByUsername(username string) (*entity.Admin, error)
	UsernameTaken(username string) (bool, error)
	NameTaken(name string, exceptID uint) (bool, error)
	Create(admin *entity.Admin) error
	Save(admin *entity.Admin) error
	Delete(id uint) error
	ReleasePainter(username string) error
}

type adminRepository struct {
	db *gorm.DB
}

func NewAdminRepository(db *gorm.DB) AdminRepository {
	return &adminRepository{db: db}
}

func (r *adminRepository) FindAll() ([]entity.Admin, error) {
	admins := []entity.Admin{}
	err := r.db.Order("id ASC").Find(&admins).Error
	return admins, err
}

func (r *adminRepository) FindByID(id uint) (*entity.Admin, error) {
	var admin entity.Admin
	if err := r.db.First(&admin, id).Error; err != nil {
		return nil, err
	}
	return &admin, nil
}

func (r *adminRepository) FindByUsername(username string) (*entity.Admin, error) {
	var admin entity.Admin
	err := r.db.Where("username = ?", username).First(&admin).Error
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

func (r *adminRepository) UsernameTaken(username string) (bool, error) {
	var count int64
	err := r.db.Model(&entity.Admin{}).
		Where("LOWER(username) = LOWER(?)", username).
		Count(&count).Error
	return count > 0, err
}

// NameTaken juga memeriksa username, karena akun tanpa nama tampil dengan username.
func (r *adminRepository) NameTaken(name string, exceptID uint) (bool, error) {
	var count int64
	err := r.db.Model(&entity.Admin{}).
		Where("LOWER(COALESCE(NULLIF(name, ''), username)) = LOWER(?) AND id <> ?", name, exceptID).
		Count(&count).Error
	return count > 0, err
}

func (r *adminRepository) Create(admin *entity.Admin) error {
	return r.db.Create(admin).Error
}

func (r *adminRepository) Save(admin *entity.Admin) error {
	return r.db.Save(admin).Error
}

func (r *adminRepository) Delete(id uint) error {
	return r.db.Delete(&entity.Admin{}, id).Error
}

// ReleasePainter mengembalikan ikon yang belum dikirim menjadi belum dibagi.
// Nama di pesanan yang sudah selesai dibiarkan sebagai catatan.
func (r *adminRepository) ReleasePainter(username string) error {
	return r.db.Exec(`
		UPDATE commission_items i SET painter_username = ''
		FROM commissions c
		WHERE c.id = i.commission_id
			AND i.painter_username = ?
			AND c.status NOT IN ('delivered', 'cancelled')`, username).Error
}
