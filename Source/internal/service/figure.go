package service

import (
	"math"
	"strings"
	"time"

	"geometryfigure/internal/models"
	"geometryfigure/internal/store"
)

type FigureService struct {
	store *store.Store
}

func NewFigureService(s *store.Store) *FigureService {
	return &FigureService{store: s}
}

type FigurePayload struct {
	CategoryID int                `json:"categoryId"`
	Name       string             `json:"name"`
	Type       string             `json:"type"`
	Color      string             `json:"color"`
	Dimensions map[string]float64 `json:"dimensions"`
}

type CalculationPayload struct {
	FigureID int `json:"figureId"`
	UserID   int `json:"userId"`
}

func (s *FigureService) Calculate(kind string, dimensions map[string]float64) (models.Metrics, error) {
	switch kind {
	case "circle":
		r, err := positive(dimensions, "radius")
		if err != nil {
			return models.Metrics{}, err
		}
		return models.Metrics{Area: valuePtr(round2(math.Pi * r * r)), Perimeter: valuePtr(round2(2 * math.Pi * r)), Formula: "S = pi * r^2; P = 2 * pi * r"}, nil
	case "rectangle":
		w, err := positive(dimensions, "width")
		if err != nil {
			return models.Metrics{}, err
		}
		h, err := positive(dimensions, "height")
		if err != nil {
			return models.Metrics{}, err
		}
		return models.Metrics{Area: valuePtr(round2(w * h)), Perimeter: valuePtr(round2(2 * (w + h))), Formula: "S = a * b; P = 2 * (a + b)"}, nil
	case "triangle":
		base, err := positive(dimensions, "base")
		if err != nil {
			return models.Metrics{}, err
		}
		height, err := positive(dimensions, "height")
		if err != nil {
			return models.Metrics{}, err
		}
		metrics := models.Metrics{Area: valuePtr(round2(base * height / 2)), Formula: "S = a * h / 2; P = a + b + c"}
		a, okA := dimensions["sideA"]
		b, okB := dimensions["sideB"]
		c, okC := dimensions["sideC"]
		if okA && okB && okC && a > 0 && b > 0 && c > 0 {
			metrics.Perimeter = valuePtr(round2(a + b + c))
		}
		return metrics, nil
	case "sphere":
		r, err := positive(dimensions, "radius")
		if err != nil {
			return models.Metrics{}, err
		}
		return models.Metrics{Area: valuePtr(round2(4 * math.Pi * r * r)), Volume: valuePtr(round2((4.0 / 3.0) * math.Pi * r * r * r)), Formula: "S = 4 * pi * r^2; V = 4/3 * pi * r^3"}, nil
	default:
		return models.Metrics{}, badRequest("Тип фигуры должен быть одним из: circle, rectangle, triangle, sphere.")
	}
}

func (s *FigureService) List() ([]models.FigureWithMetrics, error) {
	var result []models.FigureWithMetrics
	var err error
	s.store.WithRead(func(snapshot *store.Snapshot) {
		categories := snapshot.Categories()
		for _, figure := range snapshot.Figures() {
			item, itemErr := s.withMetrics(figure, categories)
			if itemErr != nil {
				err = itemErr
				return
			}
			result = append(result, item)
		}
	})
	return result, err
}

func (s *FigureService) Get(id int) (models.FigureWithMetrics, error) {
	var result models.FigureWithMetrics
	var err error
	found := false
	s.store.WithRead(func(snapshot *store.Snapshot) {
		for _, figure := range snapshot.Figures() {
			if figure.ID == id {
				found = true
				result, err = s.withMetrics(figure, snapshot.Categories())
				return
			}
		}
	})
	if !found {
		return models.FigureWithMetrics{}, notFound("Фигура")
	}
	return result, err
}

func (s *FigureService) Create(payload FigurePayload) (models.FigureWithMetrics, error) {
	if err := required(payload.Name, "name"); err != nil {
		return models.FigureWithMetrics{}, err
	}
	if payload.Dimensions == nil {
		payload.Dimensions = map[string]float64{}
	}
	if _, err := s.Calculate(payload.Type, payload.Dimensions); err != nil {
		return models.FigureWithMetrics{}, err
	}

	var created models.Figure
	var result models.FigureWithMetrics
	var err error
	s.store.WithWrite(func(snapshot *store.Snapshot) {
		if !categoryExists(snapshot.Categories(), payload.CategoryID) {
			err = notFound("Категория")
			return
		}
		now := time.Now().UTC()
		color := strings.TrimSpace(payload.Color)
		if color == "" {
			color = "#2878d8"
		}
		created = models.Figure{
			ID:         snapshot.Next("figures"),
			CategoryID: payload.CategoryID,
			Name:       strings.TrimSpace(payload.Name),
			Type:       payload.Type,
			Color:      color,
			Dimensions: payload.Dimensions,
			CreatedAt:  now,
			UpdatedAt:  now,
		}
		snapshot.AddFigure(created)
		result, err = s.withMetrics(created, snapshot.Categories())
	})
	return result, err
}

func (s *FigureService) Update(id int, payload FigurePayload) (models.FigureWithMetrics, error) {
	var result models.FigureWithMetrics
	var err error
	s.store.WithWrite(func(snapshot *store.Snapshot) {
		figures := snapshot.Figures()
		categories := snapshot.Categories()
		var current models.Figure
		found := false
		for _, figure := range figures {
			if figure.ID == id {
				current = figure
				found = true
				break
			}
		}
		if !found {
			err = notFound("Фигура")
			return
		}
		if payload.Name != "" {
			current.Name = strings.TrimSpace(payload.Name)
		}
		if payload.Type != "" {
			current.Type = payload.Type
		}
		if payload.Color != "" {
			current.Color = payload.Color
		}
		if payload.CategoryID != 0 {
			current.CategoryID = payload.CategoryID
		}
		if payload.Dimensions != nil {
			current.Dimensions = payload.Dimensions
		}
		if !categoryExists(categories, current.CategoryID) {
			err = notFound("Категория")
			return
		}
		if _, err = s.Calculate(current.Type, current.Dimensions); err != nil {
			return
		}
		current.UpdatedAt = time.Now().UTC()
		snapshot.ReplaceFigure(current)
		result, err = s.withMetrics(current, categories)
	})
	return result, err
}

func (s *FigureService) Delete(id int) error {
	var err error
	s.store.WithWrite(func(snapshot *store.Snapshot) {
		found := false
		for _, figure := range snapshot.Figures() {
			if figure.ID == id {
				found = true
				break
			}
		}
		if !found {
			err = notFound("Фигура")
			return
		}
		snapshot.DeleteFigure(id)
	})
	return err
}

func (s *FigureService) CreateCalculation(payload CalculationPayload) (models.Calculation, error) {
	var result models.Calculation
	var err error
	s.store.WithWrite(func(snapshot *store.Snapshot) {
		var figure models.Figure
		figureFound := false
		for _, item := range snapshot.Figures() {
			if item.ID == payload.FigureID {
				figure = item
				figureFound = true
				break
			}
		}
		if !figureFound {
			err = notFound("Фигура")
			return
		}
		userFound := false
		for _, user := range snapshot.Users() {
			if user.ID == payload.UserID {
				userFound = true
				break
			}
		}
		if !userFound {
			err = notFound("Пользователь")
			return
		}
		metrics, metricErr := s.Calculate(figure.Type, figure.Dimensions)
		if metricErr != nil {
			err = metricErr
			return
		}
		result = models.Calculation{
			ID:        snapshot.Next("calculations"),
			FigureID:  payload.FigureID,
			UserID:    payload.UserID,
			Area:      metrics.Area,
			Perimeter: metrics.Perimeter,
			Volume:    metrics.Volume,
			Formula:   metrics.Formula,
			CreatedAt: time.Now().UTC(),
		}
		snapshot.AddCalculation(result)
	})
	return result, err
}

func (s *FigureService) ListCalculations() []models.Calculation {
	var result []models.Calculation
	s.store.WithRead(func(snapshot *store.Snapshot) {
		users := snapshot.Users()
		figures := snapshot.Figures()
		for _, calculation := range snapshot.Calculations() {
			for _, user := range users {
				if user.ID == calculation.UserID {
					calculation.User = user.Name
				}
			}
			for _, figure := range figures {
				if figure.ID == calculation.FigureID {
					calculation.Figure = figure.Name
				}
			}
			result = append(result, calculation)
		}
	})
	return result
}

func (s *FigureService) Stats() (models.Stats, error) {
	figures, err := s.List()
	if err != nil {
		return models.Stats{}, err
	}
	var stats models.Stats
	stats.Figures = len(figures)
	for _, figure := range figures {
		if figure.Metrics.Area != nil {
			stats.TotalArea += *figure.Metrics.Area
		}
	}
	stats.TotalArea = round2(stats.TotalArea)
	s.store.WithRead(func(snapshot *store.Snapshot) {
		stats.Users = len(snapshot.Users())
		stats.Categories = len(snapshot.Categories())
		stats.Calculations = len(snapshot.Calculations())
	})
	return stats, nil
}

func (s *FigureService) withMetrics(figure models.Figure, categories []models.Category) (models.FigureWithMetrics, error) {
	metrics, err := s.Calculate(figure.Type, figure.Dimensions)
	if err != nil {
		return models.FigureWithMetrics{}, err
	}
	item := models.FigureWithMetrics{Figure: figure, Metrics: metrics}
	for _, category := range categories {
		if category.ID == figure.CategoryID {
			item.Category = category.Name
			break
		}
	}
	return item, nil
}

func categoryExists(categories []models.Category, id int) bool {
	for _, category := range categories {
		if category.ID == id {
			return true
		}
	}
	return false
}
