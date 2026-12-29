package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"time"

	// "github.com/saurabhpatel9876/olx-api/internal/httpx"
	"github.com/google/uuid"
	"github.com/saurabhpatel9876/olx-api/internal/httpx"
	"github.com/saurabhpatel9876/olx-api/internal/jobs"
	"github.com/saurabhpatel9876/olx-api/internal/middleware"
	"github.com/saurabhpatel9876/olx-api/internal/storage"
)

type listing struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Descriptin string    `json:"description"`
	Price      int64     `json:"price"`
	City       string    `json:"city"`
	UserID     uuid.UUID `json:"user_id"`
	CreatedAt  time.Time `json:"created_at"`
}

type listingHandler struct {
	db      *sql.DB
	logger  *slog.Logger
	storage *storage.Client
}

// we making this function to use struct so we called it constructor
// we now using struct so that if i future in handlefunc in route will need
// something like (db,logger,digger...) we could put in listingHandler struct
// when we will do then we will remove http.HandlerFunc return frm List()
// bcz we were using it bcz at that time we were taking List(db *sql.DB)
// now we don't doing this so we will remove
func NewListingHandler(db *sql.DB, logger *slog.Logger, storage *storage.Client) *listingHandler {
	return &listingHandler{
		db:      db,
		logger:  logger,
		storage: storage,
	}
}

func (lh listingHandler) List(w http.ResponseWriter, r *http.Request) {
	//request context scope is provided by r
	ctx := r.Context()
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		lh.logger.Error("no user ID found in context")
		httpx.Error(
			w,
			http.StatusInternalServerError,
			"something went wrong",
			httpx.CodeInternalError,
		)
		return
	}

	rows, err := lh.db.QueryContext(ctx,
		`SELECT id,title,description,price,city,user_id,created_at
		    FROM listings
			WHERE user_id=$1
			ORDER BY created_at DESC
			LIMIT 100`, userID)
	//here - ORDER BY created_at DESC: newest listings first.
	// - LIMIT 100: return at most 100 listings.

	// Why QueryContext() instead of QueryRowContext()?
	// - QueryContext() is for zero, one, or many rows.
	// - QueryRowContext() is for a query where you expect one row.

	if err != nil {
		lh.logger.Error("listing query error", "err", err)
		// log.Printf("query:%v", err)

		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	listings := []listing{}
	for rows.Next() {
		var l listing
		if err := rows.Scan(&l.ID, &l.Title, &l.Descriptin, &l.Price,
			&l.City, &l.UserID, &l.CreatedAt); err != nil {
			// log.Printf("rows.scan:%v", err)
			lh.logger.Error("rows scan error", "err", err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		// 		see here-rows.Next() doesn't put the database values into our Go struct.

		// It only advances to the next row.

		// We need another method to copy those values into Go variables.

		// That's what rows.Scan() does.

		//now here we culd give info as well
		lh.logger.Info("listing fetched", "total", len(listings))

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

	ctx := r.Context()
	// requestId := ctx.Value("requestCtxId").(string) //requestCtxId is coming from requestId.go file
	requestId := middleware.RequestIDFromContext(ctx)
	id := r.PathValue("id")

	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		lh.logger.Error("no userid found in cntext", "request_id", requestId)
		httpx.Error(w, http.StatusInternalServerError, "something went wrng", httpx.CodeInternalError)
		return
	}

	//slog 4 things->debug,info,warn,error->4 level
	// slog.Debug("debug log","listing_id", id)//debug log most information -4
	// slog.Info("info log","listing_id", id)//0
	// slog.Warn("warn log","listing_id", id)//4

	//after we add logger in struct we could replace slog with lh.logger so-
	// lh.logger.Debug("debug log", "listing_id", id)
	// lh.logger.Info("info log", "listing_id", id)
	// lh.logger.Warn("warn log", "listing_id", id)

	_, err := lh.db.ExecContext(ctx,
		`DELETE FROM listings WHERE id=$1 AND user_id=$2`, id, userID)
	//AND user_id=$2 it's important put only then authorized when can delete otherwise anyone could

	if err != nil {
		log.Printf("delete:%v", err)
		//we use slog for structured log

		// log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
		// we wanted to use this log in main()/api so we will commet here
		//slog.New-->creating new handler we using slog.New
		//bcz we wanted error in json form with slog.Error() it's
		//in plain text form

		// log.Error("delete failed", "listing_id", id, "err", err)
		// slog.Error("delete failed", "listing_id", id, "err", err)//8

		// we could replace here as well with lh.logger
		lh.logger.Error("delete failed", "listing_id", id, "request_id", requestId, "err", err)
		//now instead of log.Error we could do slog.Error as we set on default in main()
		// http.Error(w, "internal error", http.StatusInternalServerError)
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
	w.Write([]byte("ok"))

}

func (lh listingHandler) Create(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()
	// requestId := ctx.Value("requestCtxId").(string) //requestCtxId is coming from requestId.go file
	requestId := middleware.RequestIDFromContext(ctx)
	log := lh.logger.With("request_id", requestId)
	userID, ok := middleware.UserIDFromContext(ctx)
	if !ok {
		lh.logger.Error("no userid found in cntext", "request_id", requestId)
		httpx.Error(w, http.StatusInternalServerError, "something went wrng", httpx.CodeInternalError)
		return
	}
	// fmt.Println("userId:", userID)

	// var req listing //when we using this then we getting "id" value in terminal when we print req
	var req CreateListingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		lh.logger.Error("failed to deconde", "request_id", requestId, "err", err)
		httpx.Error(w, http.StatusBadRequest, "invalid_body", httpx.CodeMalformedJson)
		return
	}
	// fmt.Println(req)

	if err := req.Validate(); err != nil {
		var verr *ValidationError
		errors.As(err, &verr)
		// 		- errors.Is() checks whether an error matches a particular error value.
		// - errors.As() checks whether an error has a particular type and extracts it.

		httpx.ValidationError(w, http.StatusUnprocessableEntity, err.Error(), httpx.CodeValidationFailed, verr.Field)
		return
	}

	listingID := uuid.New()
	//objkey= uploads/c24a8cfd-336e-47f4-a9f0-61d38e075f72/7beb4ee0-4a72-43d8-a963-021d48da7e88.jpg
	sources := make([]jobs.ImageSource, 0, len(req.ImageKeys))
	imageKeys := make([]string, 0, len(req.ImageKeys))

	for _, key := range req.ImageKeys {
		log.Info("checking image ownership",
			"authenticated_user_id", userID,
			"received_image_key", key,
		)
		imageID, _, err := parseUploadKeys(key, userID)
		if err != nil {
			lh.logger.Error("failed to parse image key", "request_id", requestId, "err", err)
			httpx.Error(w, http.StatusBadRequest, "invalid_body", httpx.CodeMalformedJson)
			return
		}

		imageKeys = append(imageKeys, mintImagekey(imageID))

		//list sources []{uploadKey,finalUploadkey}
		sources = append(sources, jobs.ImageSource{
			UploadKey: key,
			ObjectKey: mintFinalObjectKey(listingID, imageID),
		})

	}

	for _, s := range sources {
		contentLength, contentType, err := lh.storage.Head(ctx, s.UploadKey)
		if errors.Is(err, storage.ErrNotFound) {
			httpx.ValidationError(w, http.StatusBadRequest, "no object found at object_key", httpx.CodeMalformedJson, "image_keys")
			return
		}
		if err != nil {
			// todo:logo<=important
			httpx.ValidationError(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError, "image_keys")
			return

		}
		if contentLength <= 0 || contentLength > maxImageBytes {

			//todo:maybe delete the object?
			httpx.ValidationError(w, http.StatusBadRequest, "uploaded object size violates the size limit", httpx.CodeValidationFailed, "image_keys")
			return

		}
		if _, ok := allowdContentTypes[contentType]; !ok {
			//todo:delete the object?
			httpx.ValidationError(w, http.StatusBadRequest, "uploaded objet has an unsupported content type", httpx.CodeInternalError, "image_keys")
			return
		}
	}

	tx, err := lh.db.BeginTx(ctx, nil)
	if err != nil {
		log.Error("begin tx failed", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "something went wrng", httpx.CodeInternalError)
		return
	}

	defer func() {
		_ = tx.Rollback()
	}()

	row := tx.QueryRowContext(ctx,
		`INSERT INTO listings (id,user_id,title,description,price,city) VALUES($1, $2, $3, $4,$5,$6) 
		RETURNING id,title,status,created_at`,
		listingID, userID, req.Title, req.Descriptin, req.Price, req.City)

	// var id string
	// var out listing
	var out CreateListingResponse
	if err := row.Scan(&out.ID, &out.Title, &out.Status, &out.CreatedAt); err != nil {
		lh.logger.Error("failed to insert", "request_id", requestId, "err", err)
		httpx.Error(w, http.StatusInternalServerError, "something went wrng", httpx.CodeInternalError)
		return
	}

	//images
	for i, imageKey := range imageKeys {
		_, err := tx.ExecContext(ctx, `
		INSERT INTO images(listing_id,object_key,position) VALUES ($1, $2, $3)`, listingID, imageKey, int16(i))
		if err != nil {
			log.Error("insert iamge failed", "object_key", imageKey, "err", err)
			httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
			return
		}
	}

	payload, err := json.Marshal(jobs.ProcessImagePayload{
		ListingID: listingID,
		Sources:   sources,
	})
	if err != nil {
		log.Error("marhsal job payload failed", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}

	_, err = tx.ExecContext(ctx, `
	INSERT INTO jobs (kind,payload) VALUES ($1,$2)`, jobs.KindProcessListingImage, payload)

	if err != nil {
		log.Error("insert job failed", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}

	//commit
	if err := tx.Commit(); err != nil {
		log.Error("commit failed", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}

	lh.logger.Info("listing created", "request_id", requestId, "listing_id", out.ID)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	// _ = json.NewEncoder(w).Encode(map[string]string{"id": id})
	_ = json.NewEncoder(w).Encode(out)
}
