package models

import "time"

type User struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Age          *int      `json:"age"`
	Role         string    `json:"role"`
	PasswordSalt string    `json:"-"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"createdAt"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type Category struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	FigureCount int    `json:"figureCount,omitempty"`
}

type Figure struct {
	ID         int                `json:"id"`
	CategoryID int                `json:"categoryId"`
	Name       string             `json:"name"`
	Type       string             `json:"type"`
	Color      string             `json:"color"`
	Dimensions map[string]float64 `json:"dimensions"`
	CreatedAt  time.Time          `json:"createdAt"`
	UpdatedAt  time.Time          `json:"updatedAt"`
}

type FigureWithMetrics struct {
	Figure
	Category string  `json:"category"`
	Metrics  Metrics `json:"metrics"`
}

type Metrics struct {
	Area      *float64 `json:"area"`
	Perimeter *float64 `json:"perimeter"`
	Volume    *float64 `json:"volume"`
	Formula   string   `json:"formula"`
}

type Calculation struct {
	ID        int       `json:"id"`
	FigureID  int       `json:"figureId"`
	UserID    int       `json:"userId"`
	Area      *float64  `json:"area"`
	Perimeter *float64  `json:"perimeter"`
	Volume    *float64  `json:"volume"`
	Formula   string    `json:"formula"`
	CreatedAt time.Time `json:"createdAt"`
	Figure    string    `json:"figure,omitempty"`
	User      string    `json:"user,omitempty"`
}

type Stats struct {
	Users        int     `json:"users"`
	Categories   int     `json:"categories"`
	Figures      int     `json:"figures"`
	Calculations int     `json:"calculations"`
	TotalArea    float64 `json:"totalArea"`
}
