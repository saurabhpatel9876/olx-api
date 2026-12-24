package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/saurabhpatel9876/olx-api/internal/httpx"
)

// const (
//
//	userIDKey ctxKey = iota + 100
//
// )
const (
	authorization = "Authorization"
)

type AuthClaims struct {
	jwt.RegisteredClaims
}

func RequireAuth(logger *slog.Logger, secret string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			ctx := r.Context()
			log := logger.With("request_id", RequestIDFromContext(ctx))
			authHeader := r.Header.Get(authorization)
			if authHeader == "" {

				log.Error("no authorization header found")
				httpx.Error(w, http.StatusUnauthorized, "auth is required", httpx.CodeUnauthenticated)
				return
			}

			//bearer token-- it written smth like that "Bearer abc1234...." but we wanted only abc1234... so we cut
			raw, ok := strings.CutPrefix(authHeader, "Bearer ") //space must give
			if !ok || raw == "" {
				log.Error("no jwt token found")
				httpx.Error(w, http.StatusUnauthorized, "auth is required", httpx.CodeUnauthenticated)
				return
			}

			var claims AuthClaims
			_, err := jwt.ParseWithClaims(raw, &claims, func(t *jwt.Token) (any, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, errors.New("unexpected signing method")
				}
				return []byte(secret), nil
			}, jwt.WithValidMethods([]string{"HS256"}))
			if err != nil {
				log.Info("token rejected", "err", err)

				httpx.Error(w, http.StatusUnauthorized, "token is invalid or expired", httpx.CodeUnauthenticated)
				return
			}

			//it's very necessary to do because id is in string but userIDKey is in uuid so we have to convert into uuid
			userID, err := uuid.Parse(claims.Subject)
			if err != nil {
				log.Error("string to uuid failed", "err", err)
				httpx.Error(w, http.StatusUnauthorized, "token is invalid or expired", httpx.CodeUnauthenticated)
				return
			}

			ctxWithUserID := context.WithValue(ctx, userIDKey, userID)

			next.ServeHTTP(w, r.WithContext(ctxWithUserID))
		})
	}

}

func UserIDFromContext(ctx context.Context) (uuid.UUID, bool) {

	// id, _ := ctx.Value(userIDKey).(uuid.UUID)
	// return id
	//user_id:00000000-0000-0000-0000-000000000000 we were getting this wehen we were doing id,_

	id, ok := ctx.Value(userIDKey).(uuid.UUID)

	return id, ok

}
