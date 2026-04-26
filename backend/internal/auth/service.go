package auth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailTaken   = errors.New("email already registered")
	ErrInvalidCreds = errors.New("invalid email or password")
	ErrInactiveUser = errors.New("account is deactivated")
)

type RegisterInput struct {
	Email         string
	Password      string
	FirstName     string
	LastName      string
	Phone         string
	PreferredLang string
}

type Service struct {
	repo   *Repository
	secret string
}

func NewService(repo *Repository, jwtSecret string) *Service {
	return &Service{repo: repo, secret: jwtSecret}
}

func (s *Service) Register(ctx context.Context, in RegisterInput) (string, *User, error) {
	_, err := s.repo.ByEmail(ctx, in.Email)
	if err == nil {
		return "", nil, ErrEmailTaken
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", nil, fmt.Errorf("check email: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", nil, fmt.Errorf("hash password: %w", err)
	}

	lang := in.PreferredLang
	if lang == "" {
		lang = "de"
	}

	id, err := s.repo.Create(ctx, User{
		Email:         in.Email,
		PasswordHash:  string(hash),
		FirstName:     in.FirstName,
		LastName:      in.LastName,
		Phone:         in.Phone,
		PreferredLang: lang,
	})
	if err != nil {
		return "", nil, fmt.Errorf("create user: %w", err)
	}

	user := &User{ID: id, Email: in.Email, FirstName: in.FirstName, LastName: in.LastName, PreferredLang: lang, Role: "user"}
	token, err := IssueToken(s.secret, id, in.Email, "user", lang)
	if err != nil {
		return "", nil, fmt.Errorf("issue token: %w", err)
	}

	return token, user, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (string, *User, error) {
	user, err := s.repo.ByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, ErrInvalidCreds
	}
	if err != nil {
		return "", nil, fmt.Errorf("get user: %w", err)
	}
	if !user.IsActive {
		return "", nil, ErrInactiveUser
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", nil, ErrInvalidCreds
	}

	token, err := IssueToken(s.secret, user.ID, user.Email, user.Role, user.PreferredLang)
	if err != nil {
		return "", nil, fmt.Errorf("issue token: %w", err)
	}

	return token, user, nil
}

func (s *Service) Me(ctx context.Context, userID uuid.UUID) (*User, error) {
	return s.repo.ByID(ctx, userID)
}

func (s *Service) UpdateProfile(ctx context.Context, userID uuid.UUID, firstName, lastName, phone, salutation, preferredLang string) error {
	return s.repo.UpdateProfile(ctx, userID, firstName, lastName, phone, salutation, preferredLang)
}

func (s *Service) SaveAvatar(ctx context.Context, userID uuid.UUID, file io.Reader, filename string) (string, error) {
	content, err := io.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("read file: %w", err)
	}
	ext := strings.ToLower(filepath.Ext(filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
		return "", fmt.Errorf("only jpg, png, webp allowed")
	}
	saveName := userID.String() + ext
	savePath := filepath.Join("uploads", "avatars", saveName)
	os.MkdirAll(filepath.Dir(savePath), 0755)
	if err := os.WriteFile(savePath, content, 0644); err != nil {
		return "", fmt.Errorf("save file: %w", err)
	}
	url := "/uploads/avatars/" + saveName
	if err := s.repo.SetAvatar(ctx, userID, url); err != nil {
		return "", fmt.Errorf("set avatar: %w", err)
	}
	return url, nil
}
