package usecase

import (
	"errors"
	"regexp"
	"strings"

	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/admin"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/admin"
	"golang.org/x/crypto/bcrypt"
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{3,30}$`)

type UserUsecase interface {
	GetAll() ([]entity.Admin, error)
	Create(req dto.CreateUserRequest) (*entity.Admin, error)
	Update(id uint, req dto.UpdateUserRequest, currentID uint) (*entity.Admin, error)
	Delete(id, currentID uint) error
}

type userUsecase struct {
	repo repository.AdminRepository
}

func NewUserUsecase(repo repository.AdminRepository) UserUsecase {
	return &userUsecase{repo: repo}
}

func hashPassword(password string) (string, error) {
	// bcrypt hanya menerima sampai 72 byte.
	if len([]rune(password)) < 8 || len(password) > 72 {
		return "", errors.New("password harus 8 sampai 72 karakter")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hashed), err
}

func (u *userUsecase) GetAll() ([]entity.Admin, error) {
	return u.repo.FindAll()
}

func (u *userUsecase) Create(req dto.CreateUserRequest) (*entity.Admin, error) {
	username := strings.TrimSpace(req.Username)
	if !usernamePattern.MatchString(username) {
		return nil, errors.New("username harus 3-30 karakter: huruf, angka, titik, garis bawah, atau tanda hubung")
	}

	taken, err := u.repo.UsernameTaken(username)
	if err != nil {
		return nil, err
	}
	if taken {
		return nil, errors.New("username sudah dipakai")
	}

	hashed, err := hashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user := &entity.Admin{Username: username, Password: hashed, Role: req.Role}
	return user, u.repo.Create(user)
}

// Update tidak boleh dipakai untuk akun sendiri, jadi selalu tersisa satu admin.
func (u *userUsecase) Update(id uint, req dto.UpdateUserRequest, currentID uint) (*entity.Admin, error) {
	if id == currentID {
		return nil, errors.New("akun sendiri diubah lewat menu Ganti Password")
	}

	user, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if req.Password != "" {
		if user.Password, err = hashPassword(req.Password); err != nil {
			return nil, err
		}
	}

	if req.Password != "" || user.Role != req.Role {
		user.TokenVersion++
	}
	user.Role = req.Role

	if err := u.repo.Save(user); err != nil {
		return nil, err
	}
	if user.Role != entity.RolePainter {
		return user, u.repo.ReleasePainter(user.Username)
	}
	return user, nil
}

func (u *userUsecase) Delete(id, currentID uint) error {
	if id == currentID {
		return errors.New("akun yang sedang dipakai tidak bisa dihapus")
	}

	user, err := u.repo.FindByID(id)
	if err != nil {
		return err
	}
	if err := u.repo.Delete(id); err != nil {
		return err
	}
	return u.repo.ReleasePainter(user.Username)
}
