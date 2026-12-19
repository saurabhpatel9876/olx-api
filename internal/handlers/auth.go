package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/saurabhpatel9876/olx-api/internal/httpx"
	"github.com/saurabhpatel9876/olx-api/internal/middleware"

	// "golang.org/x/crypto"
	"golang.org/x/crypto/bcrypt"
)

type user struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Password  string    `json:"password"`
	CreatedAt time.Time `json:"Created_at"`
}
type AuthHandler struct {
	db     *sql.DB
	logger *slog.Logger
}

func NewAuthHandler(db *sql.DB, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{
		db:     db,
		logger: logger,
	}
}

func (ah AuthHandler) Signup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	// requestId := ctx.Value("requestCtxId").(string) //requestCtxId is coming from requestId.go file
	requestId := middleware.RequestIDFromContext(ctx)

	log := ah.logger.With("request_id", requestId)

	// var req listing //when we using this then we getting "id" value in terminal when we print req
	var req SignupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Error("failed to deconde", "err", err)
		httpx.Error(w, http.StatusBadRequest, "invalid_body", httpx.CodeMalformedJson)
		return
	}

	if err := req.Validate(); err != nil {
		var verr *ValidationError
		errors.As(err, &verr)
		httpx.ValidationError(w, http.StatusUnprocessableEntity, err.Error(), httpx.CodeValidationFailed, verr.Field)
		return
	}

	//we will not put directly for password as req.Password w'll use golang.org/x/crypto

	//cost=how slow you wanted your hashing function
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		ah.logger.Error("hashing failed", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	row := ah.db.QueryRowContext(ctx,
		`INSERT INTO users (name,email,password) VALUES ($1, $2, $3) RETURNING id, created_at`, req.Name, req.Email, hash)

	var u user

	err = row.Scan(&u.ID, &u.CreatedAt)

	if err != nil {
		//now here we doing if email is same then we wanted to show better error to client
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {

			httpx.Error(w, http.StatusConflict, "email already taken", httpx.CodeConflict)
			return
		}

		log.Error("scanning failed", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}
	out := SignupResponse{
		ID:        u.ID,
		CreatedAt: u.CreatedAt,
	}

	ah.logger.Info("new user registered", "user_id", out.ID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(out)
}
