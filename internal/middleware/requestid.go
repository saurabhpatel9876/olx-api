package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

// HTTP headers allow clients and servers to exchange additional information.
// type ctxKey int

// const (
//
//	requestIDKey ctxKey = iota
//
// )
const (
	requestId = "X-Request-ID"
)

//we're making this requestid so that when any users got some error from client side
//and they wanted to talk with support team then support team could get requestId whic
//would be send by user and for this we need requestId which user could se..

func RequestId(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		id := r.Header.Get(requestId)
		if id == "" {
			id = uuid.NewString()
		}
		w.Header().Add(requestId, id) //we use this for next(middleware)
		//we even could use here w.Header().Set()
		ctx := context.WithValue(r.Context(), requestIDKey, id) //key-value pair
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// as now we replace "requestId" with requestIDkey so now we need to change in listing.go file
// as well but we don't wanted to export that's why we didn't give capital letter so we will make
// a function whic we will export
func RequestIDFromContext(ctx context.Context) string {
	requestId := ctx.Value(requestIDKey).(string)
	return requestId
}
