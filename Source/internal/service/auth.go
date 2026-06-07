package service

import (
	"strings"

	"geometryfigure/internal/models"
	"geometryfigure/internal/security"
	"geometryfigure/internal/store"
)

type AuthService struct {
	store *store.Store
	users *UserService
}

func NewAuthService(s *store.Store, users *UserService) *AuthService {
	return &AuthService{store: s, users: users}
}

type LoginPayload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterPayload struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Age      *int   `json:"age"`
	Password string `json:"password"`
}

func (s *AuthService) Login(payload LoginPayload) (models.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(payload.Email))
	if err := required(email, "email"); err != nil {
		return models.AuthResponse{}, err
	}
	if err := required(payload.Password, "password"); err != nil {
		return models.AuthResponse{}, err
	}

	var user models.User
	found := false
	s.store.WithRead(func(snapshot *store.Snapshot) {
		for _, item := range snapshot.Users() {
			if strings.EqualFold(item.Email, email) {
				user = item
				found = true
				return
			}
		}
	})
	if !found || !security.VerifyPassword(payload.Password, user.PasswordSalt, user.PasswordHash) {
		return models.AuthResponse{}, HTTPError{Status: 401, Message: "Неверный email или пароль."}
	}

	token, err := security.NewToken()
	if err != nil {
		return models.AuthResponse{}, err
	}
	s.store.WithWrite(func(snapshot *store.Snapshot) {
		snapshot.SaveSession(token, user.ID)
	})
	return models.AuthResponse{Token: token, User: user}, nil
}

func (s *AuthService) Register(payload RegisterPayload) (models.AuthResponse, error) {
	if err := required(payload.Password, "password"); err != nil {
		return models.AuthResponse{}, err
	}
	user, err := s.users.Create(UserPayload{
		Name:     payload.Name,
		Email:    payload.Email,
		Age:      payload.Age,
		Role:     "viewer",
		Password: payload.Password,
	})
	if err != nil {
		return models.AuthResponse{}, err
	}
	token, err := security.NewToken()
	if err != nil {
		return models.AuthResponse{}, err
	}
	s.store.WithWrite(func(snapshot *store.Snapshot) {
		snapshot.SaveSession(token, user.ID)
	})
	return models.AuthResponse{Token: token, User: user}, nil
}

func (s *AuthService) Me(token string) (models.User, error) {
	var user models.User
	found := false
	s.store.WithRead(func(snapshot *store.Snapshot) {
		user, found = snapshot.UserByToken(token)
	})
	if !found {
		return models.User{}, HTTPError{Status: 401, Message: "Требуется авторизация."}
	}
	return user, nil
}

func (s *AuthService) Logout(token string) {
	s.store.WithWrite(func(snapshot *store.Snapshot) {
		snapshot.DeleteSession(token)
	})
}
