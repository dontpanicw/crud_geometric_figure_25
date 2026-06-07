package service

import (
	"strings"
	"time"

	"geometryfigure/internal/models"
	"geometryfigure/internal/security"
	"geometryfigure/internal/store"
)

type UserService struct {
	store *store.Store
}

func NewUserService(s *store.Store) *UserService {
	return &UserService{store: s}
}

type UserPayload struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Age      *int   `json:"age"`
	Role     string `json:"role"`
	Password string `json:"password"`
}

func (s *UserService) List() []models.User {
	var users []models.User
	s.store.WithRead(func(snapshot *store.Snapshot) {
		users = snapshot.Users()
	})
	return users
}

func (s *UserService) Get(id int) (models.User, error) {
	var result models.User
	found := false
	s.store.WithRead(func(snapshot *store.Snapshot) {
		for _, user := range snapshot.Users() {
			if user.ID == id {
				result = user
				found = true
				return
			}
		}
	})
	if !found {
		return models.User{}, notFound("Пользователь")
	}
	return result, nil
}

func (s *UserService) Create(payload UserPayload) (models.User, error) {
	if err := required(payload.Name, "name"); err != nil {
		return models.User{}, err
	}
	email := strings.ToLower(strings.TrimSpace(payload.Email))
	if err := required(email, "email"); err != nil {
		return models.User{}, err
	}
	if err := validEmail(email); err != nil {
		return models.User{}, err
	}
	if payload.Age != nil && (*payload.Age < 0 || *payload.Age > 120) {
		return models.User{}, badRequest("Поле 'age' должно быть целым числом от 0 до 120.")
	}

	role := payload.Role
	if role != "admin" && role != "editor" {
		role = "viewer"
	}
	password := payload.Password
	if password == "" {
		password = "password123"
	}
	salt, hash, hashErr := security.HashPassword(password)
	if hashErr != nil {
		return models.User{}, badRequest("Пароль должен содержать не менее 6 символов.")
	}

	var created models.User
	var err error
	s.store.WithWrite(func(snapshot *store.Snapshot) {
		for _, user := range snapshot.Users() {
			if strings.EqualFold(user.Email, email) {
				err = conflict("Пользователь с таким email уже существует.")
				return
			}
		}
		created = models.User{
			ID:           snapshot.Next("users"),
			Name:         strings.TrimSpace(payload.Name),
			Email:        email,
			Age:          payload.Age,
			Role:         role,
			PasswordSalt: salt,
			PasswordHash: hash,
			CreatedAt:    time.Now().UTC(),
		}
		snapshot.AddUser(created)
	})
	if err != nil {
		return models.User{}, err
	}
	return created, nil
}
