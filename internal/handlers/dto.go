package handlers

import (
	"fmt"
	"strings"
	"time"
)

// here we will put same listing struct but we will remove id and createdAt so now id/time will not appear
type CreateListingRequest struct {
	Title      string   `json:"title"`
	Descriptin string   `json:"description"`
	Price      int64    `json:"price"`
	City       string   `json:"city"`
	ImageKeys  []string `json:"image_keys"`
}

type CreateListingResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Msg)
}

func (req CreateListingRequest) Validate() error {
	if strings.TrimSpace(req.Title) == "" {
		return &ValidationError{Field: "title", Msg: "must not be empty"}
	}

	if strings.TrimSpace(req.Descriptin) == "" {
		return &ValidationError{Field: "description", Msg: "must not be empty"}
	}

	if req.Price <= 0 {
		return &ValidationError{Field: "price", Msg: "must be greater than zero"}
	}

	if strings.TrimSpace(req.City) == "" {
		return &ValidationError{Field: "title", Msg: "must not be empty"}
	}
	return nil
}
