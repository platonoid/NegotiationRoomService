package http

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"negotiation_room_service/internal/application"
	"negotiation_room_service/internal/auth"
)

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		header := request.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			writeError(writer, http.StatusUnauthorized, application.CodeUnauthorized, "unauthorized")
			return
		}

		token := strings.TrimPrefix(header, "Bearer ")
		claims, err := auth.Parse(token)
		if err != nil {
			writeError(writer, http.StatusUnauthorized, application.CodeUnauthorized, "unauthorized")
			return
		}

		userID, err := uuid.Parse(claims.UserID)
		if err != nil {
			writeError(writer, http.StatusUnauthorized, application.CodeUnauthorized, "unauthorized")
			return
		}

		ctx := context.WithValue(request.Context(), "auth", authContext{
			UserID: userID,
			Role:   string(claims.Role),
		})

		next(writer, request.WithContext(ctx))
	}
}

func currentAuth(request *http.Request) authContext {
	return request.Context().Value("auth").(authContext)
}
