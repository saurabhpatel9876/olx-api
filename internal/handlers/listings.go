package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type listing struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Descriptin string    `json:"description"`
	Price      string    `json:"price"`
	City       string    `json:"city"`
	CreatedAt  time.Time `json:"created_at"`
}

type listingHandler struct {
	db *sql.DB
}

// we making this function to use struct so we called it constructor
// we now using struct so that if i future in handlefunc in route will need
// something like (db,logger,digger...) we could put in listingHandler struct
// when we will do then we will remove http.HandlerFunc return frm List()
// bcz we were using it bcz at that time we were taking List(db *sql.DB)
// now we don't doing this so we will remove
func NewListingHandler(db *sql.DB) *listingHandler {
	return &listingHandler{
		db: db,
	}
}

func (lh listingHandler) List(w http.ResponseWriter, r *http.Request) {
	//request context scope is provided by r
	ctx := r.Context()
	rows, err := lh.db.QueryContext(ctx,
		`SELECT id,title,description,price,city,created_at
		    FROM listings
			ORDER BY created_at DESC
			LIMIT 100`)

	if err != nil {
		log.Printf("query:%v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	listings := []listing{}
	for rows.Next() {
		var l listing
		if err := rows.Scan(&l.ID, &l.Title, &l.Descriptin, &l.Price,
			&l.City, &l.CreatedAt); err != nil {
			log.Printf("rows.scan:%v", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		listings = append(listings, l)
	}
	if err := rows.Err(); err != nil {
		log.Printf("rows.err: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// w.Write([]byte("all ok"))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(listings) //we using _ this bcz
	//json. return error but we don't wanted to return error
}

func (lh listingHandler) Delete(w http.ResponseWriter, r *http.Request) {

	id := r.PathValue("id")
	ctx := r.Context()

	_, err := lh.db.ExecContext(ctx,
		`DELETE FROM listings WHERE id=$1`, id)

	if err != nil {
		log.Printf("delete:%v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
	w.Write([]byte("ok"))

}
