package service

import (
	"strings"

	"geometryfigure/internal/models"
	"geometryfigure/internal/store"
)

type CategoryService struct {
	store *store.Store
}

func NewCategoryService(s *store.Store) *CategoryService {
	return &CategoryService{store: s}
}

type CategoryPayload struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (s *CategoryService) List() []models.Category {
	var result []models.Category
	s.store.WithRead(func(snapshot *store.Snapshot) {
		categories := snapshot.Categories()
		figures := snapshot.Figures()
		for _, category := range categories {
			for _, figure := range figures {
				if figure.CategoryID == category.ID {
					category.FigureCount++
				}
			}
			result = append(result, category)
		}
	})
	return result
}

func (s *CategoryService) Get(id int) (models.Category, error) {
	var result models.Category
	found := false
	s.store.WithRead(func(snapshot *store.Snapshot) {
		for _, category := range snapshot.Categories() {
			if category.ID == id {
				result = category
				found = true
				return
			}
		}
	})
	if !found {
		return models.Category{}, notFound("Категория")
	}
	return result, nil
}

func (s *CategoryService) Create(payload CategoryPayload) (models.Category, error) {
	if err := required(payload.Name, "name"); err != nil {
		return models.Category{}, err
	}
	var created models.Category
	s.store.WithWrite(func(snapshot *store.Snapshot) {
		created = models.Category{
			ID:          snapshot.Next("categories"),
			Name:        strings.TrimSpace(payload.Name),
			Description: strings.TrimSpace(payload.Description),
		}
		snapshot.AddCategory(created)
	})
	return created, nil
}

func (s *CategoryService) Update(id int, payload CategoryPayload) (models.Category, error) {
	var updated models.Category
	var err error
	s.store.WithWrite(func(snapshot *store.Snapshot) {
		found := false
		for _, category := range snapshot.Categories() {
			if category.ID == id {
				updated = category
				found = true
				break
			}
		}
		if !found {
			err = notFound("Категория")
			return
		}
		if payload.Name != "" {
			updated.Name = strings.TrimSpace(payload.Name)
		}
		updated.Description = strings.TrimSpace(payload.Description)
		snapshot.ReplaceCategory(updated)
	})
	return updated, err
}

func (s *CategoryService) Delete(id int) error {
	var err error
	s.store.WithWrite(func(snapshot *store.Snapshot) {
		exists := false
		for _, category := range snapshot.Categories() {
			if category.ID == id {
				exists = true
				break
			}
		}
		if !exists {
			err = notFound("Категория")
			return
		}
		for _, figure := range snapshot.Figures() {
			if figure.CategoryID == id {
				err = conflict("Нельзя удалить категорию, пока к ней привязаны фигуры.")
				return
			}
		}
		snapshot.DeleteCategory(id)
	})
	return err
}
