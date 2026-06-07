package store

import (
	"sync"
	"time"

	"geometryfigure/internal/models"
	"geometryfigure/internal/security"
)

type Store struct {
	mu           sync.RWMutex
	users        []models.User
	categories   []models.Category
	figures      []models.Figure
	calculations []models.Calculation
	sessions     map[string]int
	next         map[string]int
}

func New() *Store {
	now := time.Now().UTC()
	age19, age21, age20 := 19, 21, 20
	adminSalt, adminHash := mustHash("admin123")
	editorSalt, editorHash := mustHash("editor123")
	viewerSalt, viewerHash := mustHash("viewer123")

	return &Store{
		users: []models.User{
			{ID: 1, Name: "Валерий Чечетин", Email: "valeriy.chechetin@example.com", Age: &age19, Role: "admin", PasswordSalt: adminSalt, PasswordHash: adminHash, CreatedAt: now},
			{ID: 2, Name: "Анна Геометриева", Email: "anna.geo@example.com", Age: &age21, Role: "editor", PasswordSalt: editorSalt, PasswordHash: editorHash, CreatedAt: now},
			{ID: 3, Name: "Иван Наблюдатель", Email: "viewer@example.com", Age: &age20, Role: "viewer", PasswordSalt: viewerSalt, PasswordHash: viewerHash, CreatedAt: now},
		},
		categories: []models.Category{
			{ID: 1, Name: "Плоские фигуры", Description: "Фигуры на плоскости: круги, прямоугольники, треугольники."},
			{ID: 2, Name: "Многоугольники", Description: "Фигуры с несколькими сторонами и углами."},
			{ID: 3, Name: "Объемные тела", Description: "Пространственные фигуры с объемом."},
			{ID: 4, Name: "Учебные шаблоны", Description: "Набор фигур для демонстрации формул."},
		},
		figures: []models.Figure{
			{ID: 1, CategoryID: 1, Name: "Круг R=5", Type: "circle", Color: "#2878d8", Dimensions: map[string]float64{"radius": 5}, CreatedAt: now, UpdatedAt: now},
			{ID: 2, CategoryID: 1, Name: "Прямоугольник 8x4", Type: "rectangle", Color: "#2f9e44", Dimensions: map[string]float64{"width": 8, "height": 4}, CreatedAt: now, UpdatedAt: now},
			{ID: 3, CategoryID: 2, Name: "Треугольник 6-5-5", Type: "triangle", Color: "#f08c00", Dimensions: map[string]float64{"base": 6, "height": 4, "sideA": 5, "sideB": 5, "sideC": 6}, CreatedAt: now, UpdatedAt: now},
			{ID: 4, CategoryID: 3, Name: "Сфера R=3", Type: "sphere", Color: "#9c36b5", Dimensions: map[string]float64{"radius": 3}, CreatedAt: now, UpdatedAt: now},
		},
		next: map[string]int{
			"users":        4,
			"categories":   5,
			"figures":      5,
			"calculations": 1,
		},
		sessions: map[string]int{},
	}
}

func mustHash(password string) (string, string) {
	salt, hash, err := security.HashPassword(password)
	if err != nil {
		panic(err)
	}
	return salt, hash
}

func (s *Store) WithRead(fn func(*Snapshot)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	fn(&Snapshot{s: s})
}

func (s *Store) WithWrite(fn func(*Snapshot)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&Snapshot{s: s})
}

type Snapshot struct {
	s *Store
}

func (x *Snapshot) Users() []models.User {
	return append([]models.User(nil), x.s.users...)
}

func (x *Snapshot) Categories() []models.Category {
	return append([]models.Category(nil), x.s.categories...)
}

func (x *Snapshot) Figures() []models.Figure {
	return append([]models.Figure(nil), x.s.figures...)
}

func (x *Snapshot) Calculations() []models.Calculation {
	return append([]models.Calculation(nil), x.s.calculations...)
}

func (x *Snapshot) UserByToken(token string) (models.User, bool) {
	userID, ok := x.s.sessions[token]
	if !ok {
		return models.User{}, false
	}
	for _, user := range x.s.users {
		if user.ID == userID {
			return user, true
		}
	}
	return models.User{}, false
}

func (x *Snapshot) Next(entity string) int {
	id := x.s.next[entity]
	x.s.next[entity] = id + 1
	return id
}

func (x *Snapshot) AddUser(user models.User) {
	x.s.users = append(x.s.users, user)
}

func (x *Snapshot) SaveSession(token string, userID int) {
	x.s.sessions[token] = userID
}

func (x *Snapshot) DeleteSession(token string) {
	delete(x.s.sessions, token)
}

func (x *Snapshot) AddCategory(category models.Category) {
	x.s.categories = append(x.s.categories, category)
}

func (x *Snapshot) ReplaceCategory(category models.Category) {
	for i := range x.s.categories {
		if x.s.categories[i].ID == category.ID {
			x.s.categories[i] = category
			return
		}
	}
}

func (x *Snapshot) DeleteCategory(id int) {
	for i := range x.s.categories {
		if x.s.categories[i].ID == id {
			x.s.categories = append(x.s.categories[:i], x.s.categories[i+1:]...)
			return
		}
	}
}

func (x *Snapshot) AddFigure(figure models.Figure) {
	x.s.figures = append(x.s.figures, figure)
}

func (x *Snapshot) ReplaceFigure(figure models.Figure) {
	for i := range x.s.figures {
		if x.s.figures[i].ID == figure.ID {
			x.s.figures[i] = figure
			return
		}
	}
}

func (x *Snapshot) DeleteFigure(id int) {
	for i := range x.s.figures {
		if x.s.figures[i].ID == id {
			x.s.figures = append(x.s.figures[:i], x.s.figures[i+1:]...)
			return
		}
	}
}

func (x *Snapshot) AddCalculation(calculation models.Calculation) {
	x.s.calculations = append(x.s.calculations, calculation)
}
