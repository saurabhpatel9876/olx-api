package handlers

import "time"

//here we will put same listing struct but we will remove id and createdAt so now id/time will not appear
type CreateListingRequest struct {
	Title      string `json:"title"`
	Descriptin string `json:"description"`
	Price      int64  `json:"price"`
	City       string `json:"city"`
}

type CreateListingResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
}
