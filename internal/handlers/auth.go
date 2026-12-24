package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/saurabhpatel9876/olx-api/internal/config"
	"github.com/saurabhpatel9876/olx-api/internal/httpx"
	"github.com/saurabhpatel9876/olx-api/internal/middleware"

	// "golang.org/x/crypto"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var dummyHash = []byte("$2a$10$.hEG5BW69mR7qFaVLDbWdOF0ANhWIWMk0nrdeOd11aVQGW5cufMhK")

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
	cfg    config.Config
}

func NewAuthHandler(db *sql.DB, logger *slog.Logger, cfg config.Config) *AuthHandler {
	return &AuthHandler{
		db:     db,
		logger: logger,
		cfg:    cfg,
	}
}

func (ah AuthHandler) Signup(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	// requestId := ctx.Value("requestCtxId").(string) //requestCtxId is coming from requestId.go file
	requestId := middleware.RequestIDFromContext(ctx)

	log := ah.logger.With("request_id", requestId)
	// 	This creates a logger containing the request ID as a persistent attribute.
	// For example:
	// log.Error("failed to decode", "err", err)
	// The request ID will automatically be included in that log entry.
	// This is useful because we can connect multiple log messages belonging to the same HTTP request.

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
		//it hold PostgreSQL-specific error details.
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {

			//23505 means unique_violation.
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

func (ah AuthHandler) Signin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	// requestId := ctx.Value("requestCtxId").(string) //requestCtxId is coming from requestId.go file
	requestId := middleware.RequestIDFromContext(ctx)

	log := ah.logger.With("request_id", requestId)

	// var req listing //when we using this then we getting "id" value in terminal when we print req
	var req SigninRequest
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

	var u user
	row := ah.db.QueryRowContext(ctx,
		`SELECT id,email,password FROM users WHERE email=$1`, req.Email)
	err := row.Scan(&u.ID, &u.Email, &u.Password)
	if err != nil {
		//we're checking that email exist or not if not then error
		if errors.Is(err, sql.ErrNoRows) {
		_:
			bcrypt.CompareHashAndPassword(dummyHash, []byte(req.Password))
			httpx.Error(w, http.StatusUnauthorized, "email or password doesn't match", httpx.CodeUnauthenticated)
			return
		}

		//other error than email exist or not
		log.Error("find user by email failed", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "something went wrong", httpx.CodeInternalError)
		return
	}

	if err = bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)); err != nil {
		log.Warn("password mismatch", "user_id", u.ID)
		httpx.Error(w, http.StatusUnauthorized, "email or password doesn't match", httpx.CodeUnauthenticated)
		return
	}

	tokenTTL := 24 * time.Hour
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   u.ID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(tokenTTL)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(ah.cfg.JwtKey))
	if err != nil {
		log.Error("jwet signed failed", "err", err)
		httpx.Error(w, http.StatusInternalServerError, "something went wrongt", httpx.CodeInternalError)
		return
	}
	out := SigninResponse{
		Token:     signed,
		ExpiresIn: int(tokenTTL.Seconds()),
	}
	ah.logger.Info("new user logged in", "user_id", u.ID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(out)
}
