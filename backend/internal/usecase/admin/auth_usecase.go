package usecase

import (
	"errors"

	"github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto"
	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/admin"
	repository "github.com/nathanchristiawan02/icon-commission-system-backend/internal/repository/admin"
	"github.com/nathanchristiawan02/icon-commission-system-backend/pkg"
	"golang.org/x/crypto/bcrypt"
)

type AuthUsecase interface {
	Login(req dto.LoginRequest) (*dto.LoginResponse, error)
	ChangePassword(id uint, req dto.ChangePasswordRequest) (*dto.LoginResponse, error)
}

type authUsecase struct {
	adminRepo repository.AdminRepository
}

func NewAuthUsecase(adminRepo repository.AdminRepository) AuthUsecase {
	return &authUsecase{adminRepo: adminRepo}
}

func (u *authUsecase) Login(req dto.LoginRequest) (*dto.LoginResponse, error) {
	admin, err := u.adminRepo.FindByUsername(req.Username)
	if err != nil {
		return nil, errors.New("username atau password salah")
	}

	err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(req.Password))
	if err != nil {
		return nil, errors.New("username atau password salah")
	}

	return loginResponse(admin)
}

// ChangePassword mengakhiri login di perangkat lain dan memberi token baru.
func (u *authUsecase) ChangePassword(id uint, req dto.ChangePasswordRequest) (*dto.LoginResponse, error) {
	admin, err := u.adminRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(req.CurrentPassword)) != nil {
		return nil, errors.New("password sekarang salah")
	}

	if admin.Password, err = hashPassword(req.NewPassword); err != nil {
		return nil, err
	}
	admin.TokenVersion++

	if err := u.adminRepo.Save(admin); err != nil {
		return nil, err
	}

	return loginResponse(admin)
}

func loginResponse(admin *entity.Admin) (*dto.LoginResponse, error) {
	token, err := pkg.GenerateToken(admin.ID, admin.Username, admin.TokenVersion)
	if err != nil {
		return nil, errors.New("gagal generate token")
	}

	return &dto.LoginResponse{
		Token:    token,
		Username: admin.Username,
		Name:     admin.Name,
		Role:     admin.Role,
	}, nil
}
