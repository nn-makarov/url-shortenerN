package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v4"

	"url-shortener/internal/models"
	"url-shortener/internal/repository"
)

// Claims — типизированные claims вместо jwt.MapClaims.
// Раньше user_id доставался как (*claims)["user_id"].(float64) без проверки:
// токен без этого поля ронял горутину паникой.
type Claims struct {
	UserID int64 `json:"user_id"`
	jwt.RegisteredClaims
}

// AuthService — регистрация, вход и выпуск токенов.
type AuthService struct {
	users     *repository.UserRepository
	jwtSecret []byte
	jwtTTL    time.Duration
}

func NewAuthService(users *repository.UserRepository, jwtSecret []byte, jwtTTL time.Duration) *AuthService {
	return &AuthService{users: users, jwtSecret: jwtSecret, jwtTTL: jwtTTL}
}

// Register создаёт пользователя и сразу выдаёт токен.
func (s *AuthService) Register(ctx context.Context, req *models.RegisterRequest) (*models.AuthResponse, error) {
	if err := models.ValidateEmail(req.Email); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrValidation, err)
	}
	if err := models.ValidatePassword(req.Password); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrValidation, err)
	}

	hash, err := models.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("не удалось захешировать пароль: %w", err)
	}

	user, err := s.users.Create(ctx, models.NormalizeEmail(req.Email), hash)
	if errors.Is(err, repository.ErrConflict) {
		return nil, fmt.Errorf("%w: пользователь с таким email уже зарегистрирован", ErrConflict)
	}
	if err != nil {
		return nil, err
	}

	return s.authResponse(user)
}

// Login проверяет пару email/пароль.
func (s *AuthService) Login(ctx context.Context, req *models.LoginRequest) (*models.AuthResponse, error) {
	if req.Email == "" || req.Password == "" {
		return nil, fmt.Errorf("%w: email и пароль обязательны", ErrValidation)
	}

	user, err := s.users.GetByEmail(ctx, models.NormalizeEmail(req.Email))
	if errors.Is(err, repository.ErrNotFound) {
		// Одинаковый ответ для «нет юзера» и «неверный пароль»,
		// чтобы не давать перечислять зарегистрированные адреса.
		return nil, ErrInvalidLogin
	}
	if err != nil {
		return nil, err
	}

	if !models.VerifyPassword(user.PasswordHash, req.Password) {
		return nil, ErrInvalidLogin
	}

	return s.authResponse(user)
}

func (s *AuthService) authResponse(user *models.User) (*models.AuthResponse, error) {
	token, err := s.GenerateToken(user.ID)
	if err != nil {
		return nil, err
	}

	return &models.AuthResponse{ID: user.ID, Email: user.Email, Token: token}, nil
}

// GenerateToken выпускает подписанный HS256-токен.
func (s *AuthService) GenerateToken(userID int64) (string, error) {
	now := time.Now()

	claims := Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprintf("%d", userID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.jwtTTL)),
		},
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("не удалось подписать токен: %w", err)
	}

	return signed, nil
}
