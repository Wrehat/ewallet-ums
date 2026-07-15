package domain

import (
	"context"
	"errors"
	"time"

	jwtutil "github.com/Wrehat/ewallet-ums/pkg/jwtUtil"
	"github.com/go-playground/validator/v10"
)

type User struct {
	ID          int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Username    string    `json:"username" gorm:"column:username;type:varchar(20)"`
	Email       string    `json:"email" gorm:"column:email;type:varchar(50)"`
	PhoneNumber string    `json:"phone_number" gorm:"column:phone_number;type:varchar(15)"`
	FullName    string    `json:"full_name" gorm:"column:full_name;type:varchar(100)"`
	Address     string    `json:"address" gorm:"column:address;type:text"`
	Dob         string    `json:"dob" gorm:"column:dob;type:date"`
	Password    string    `json:"password,omitempty" gorm:"column:password;type:varchar(255)"`
	CreatedAt   time.Time `json:"-"`
	UpdatedAt   time.Time `json:"-"`
}

func (u *User) TableName() string { return "users" }

type UserSession struct {
	ID                  uint      `gorm:"primaryKey;autoIncrement"`
	UserID              uint      `json:"user_id" gorm:"column:user_id;type:int" validate:"required"`
	Token               string    `json:"token" gorm:"column:token;type:text" validate:"required"`
	RefreshToken        string    `json:"refresh_token" gorm:"column:refresh_token;type:text" validate:"required"`
	TokenExpired        time.Time `json:"-" validate:"required"`
	RefreshTokenExpired time.Time `json:"-" validate:"required"`
}

func (u *UserSession) TableName() string { return "user_sessions" }
func (u *UserSession) Validate() error {
	return validator.New().Struct(u)
}

type UserRepository interface {
	CreateUser(ctx context.Context, user *User) error
	GetUser(ctx context.Context, username string) (*User, error)
	GetUserByID(ctx context.Context, id int) (*User, error)
	CreateSession(ctx context.Context, session *UserSession) error
	GetUserSessionByToken(ctx context.Context, token string) (*UserSession, error)
	DeleteUserSession(ctx context.Context, token string) error
	GetUserSessionByRefreshToken(ctx context.Context, refreshToken string) (*UserSession, error)
	UpdateTokenByRefreshToken(ctx context.Context, token, refreshToken string, tokenExpired time.Time) error
}

type UserUseCase interface {
	Register(ctx context.Context, req User) (User, error)
	Login(ctx context.Context, username, password string) (User, string, string, error)
	Logout(ctx context.Context, token string) error
	Refresh(ctx context.Context, refreshToken string) (string, error)
	ValidateToken(ctx context.Context, token string) (*jwtutil.ClaimToken, error)
}

var (
	ErrEmailDuplicate     = errors.New("Email sudah terdaftar. Silahkan gunakan email lain")
	ErrUserNotFound       = errors.New("Pengguna tidak ditemukan.")
	ErrInvalidCredentials = errors.New("Email atau password anda salah.")
	ErrRecordNotFound     = errors.New("Data tidak ditemukan.")
	ErrTokenExpired       = errors.New("Token sudah kadaluarsa.")
)
