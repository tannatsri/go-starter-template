package middlewear

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

const (
	reqIDKey = "X-Request-ID"
)

func RequestIDMiddleware(
	next http.Handler,
) http.Handler {

	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		requestID := uuid.NewString()

		w.Header().Set(
			reqIDKey,
			requestID,
		)

		next.ServeHTTP(
			w,
			r.WithContext(WithRequestID(r.Context(), requestID)),
		)
	})
}
func WithRequestID(
	ctx context.Context,
	requestID string,
) context.Context {
	return context.WithValue(
		ctx,
		reqIDKey,
		requestID,
	)
}

func GetRequestID(
	ctx context.Context,
) string {

	requestID, ok := ctx.Value(
		reqIDKey,
	).(string)

	if !ok {
		return ""
	}

	return requestID
}
