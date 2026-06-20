package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserInactive       = errors.New("user is inactive")
	ErrEmailTaken         = errors.New("email already registered")
	ErrUnauthorized       = errors.New("unauthorized")
)

// Principal is the authenticated user resolved from a session token.
type Principal struct {
	UserID uuid.UUID
	FirmID uuid.UUID
	Email  string
	Name   string
	Roles  []string
}

// IsSuperAdmin reports whether the principal holds the platform SuperAdmin role.
func (p *Principal) IsSuperAdmin() bool {
	for _, role := range p.Roles {
		if role == RoleSuperAdmin {
			return true
		}
	}
	return false
}

type Service struct {
	repo *Repository
}

type LoginResult struct {
	SessionToken string
	ExpiresAt    time.Time
	User         UserResponse
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*LoginResult, error) {
	user, err := s.repo.FindUserByEmail(ctx, normalizeEmail(req.Email))

	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if !user.isActive() {
		return nil, ErrUserInactive
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	plainToken, tokenHash, err := generateSessionToken()

	if err != nil {
		return nil, err
	}

	expiresAt := time.Now().UTC().Add(24 * time.Hour)

	if err := s.repo.CreateSession(ctx, user.ID, user.FirmID, tokenHash, expiresAt); err != nil {
		return nil, err
	}

	if err := s.repo.UpdateLastLogin(ctx, user.ID); err != nil {
		return nil, err
	}

	return &LoginResult{
		SessionToken: plainToken,
		ExpiresAt:    expiresAt,
		User: UserResponse{
			ID:     user.ID.String(),
			FirmID: user.FirmID.String(),
			Email:  user.Email,
			Name:   user.Name,
			Roles:  user.Roles,
		},
	}, nil
}

// Register creates a new firm and its first user, then returns that user.
func (s *Service) Register(ctx context.Context, req RegisterRequest) (*UserResponse, error) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.CreateFirmWithUser(
		ctx,
		strings.TrimSpace(req.FirmName),
		normalizeEmail(req.Email),
		string(passwordHash),
		strings.TrimSpace(req.Name),
	)
	if err != nil {
		return nil, err
	}

	return &UserResponse{
		ID:     user.ID.String(),
		FirmID: user.FirmID.String(),
		Email:  user.Email,
		Name:   user.Name,
	}, nil
}

// Authenticate resolves a plaintext session token to its Principal, validating
// that the session is active and the user is not deactivated.
func (s *Service) Authenticate(ctx context.Context, plainToken string) (*Principal, error) {
	if plainToken == "" {
		return nil, ErrUnauthorized
	}

	user, err := s.repo.FindSessionUser(ctx, hashToken(plainToken))
	if err != nil {
		return nil, ErrUnauthorized
	}

	if !user.isActive() {
		return nil, ErrUnauthorized
	}

	return &Principal{
		UserID: user.ID,
		FirmID: user.FirmID,
		Email:  user.Email,
		Name:   user.Name,
		Roles:  user.Roles,
	}, nil
}

// EnsureSuperAdmin bootstraps the platform superadmin from configured
// credentials (called at startup). Idempotent.
func (s *Service) EnsureSuperAdmin(ctx context.Context, email, password, name string) error {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.repo.EnsureSuperAdmin(ctx, normalizeEmail(email), string(passwordHash), name)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func hashToken(plainToken string) string {
	hash := sha256.Sum256([]byte(plainToken))
	return hex.EncodeToString(hash[:])
}

func generateSessionToken() (string, string, error) {
	raw := make([]byte, 32)

	if _, err := rand.Read(raw); err != nil {
		return "", "", err
	}

	plainToken := base64.RawStdEncoding.EncodeToString(raw)

	return plainToken, hashToken(plainToken), nil
}
