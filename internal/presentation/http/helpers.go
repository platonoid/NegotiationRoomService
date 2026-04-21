package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"schedule_service/internal/application"

	"github.com/google/uuid"
)

func writeJSON(writer http.ResponseWriter, statusCode int, body any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	_ = json.NewEncoder(writer).Encode(body)
}

func writeAppError(writer http.ResponseWriter, err error) {
	var appErr *application.AppError
	if errors.As(err, &appErr) {
		writeError(writer, statusFromCode(appErr.Code), appErr.Code, appErr.Message)
		return
	}

	writeError(writer, http.StatusInternalServerError, application.CodeInternalError, "internal server error")
}

func writeError(writer http.ResponseWriter, statusCode int, code application.ErrorCode, message string) {
	var response errorResponse
	response.Error.Code = code
	response.Error.Message = message
	writeJSON(writer, statusCode, response)
}

func statusFromCode(code application.ErrorCode) int {
	switch code {
	case application.CodeInvalidRequest:
		return http.StatusBadRequest
	case application.CodeUnauthorized:
		return http.StatusUnauthorized
	case application.CodeForbidden:
		return http.StatusForbidden
	case application.CodeRoomNotFound, application.CodeSlotNotFound, application.CodeBookingNotFound, application.CodeNotFound:
		return http.StatusNotFound
	case application.CodeScheduleExists, application.CodeSlotAlreadyBooked:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

func parsePage(request *http.Request) (int, int, error) {
	pageValue := 1
	pageSizeValue := 20

	if value := request.URL.Query().Get("page"); value != "" {
		number, err := strconv.Atoi(value)
		if err != nil || number < 1 {
			return 0, 0, errors.New("invalid page")
		}
		pageValue = number
	}

	if value := request.URL.Query().Get("pageSize"); value != "" {
		number, err := strconv.Atoi(value)
		if err != nil || number < 1 || number > 100 {
			return 0, 0, errors.New("invalid pageSize")
		}
		pageSizeValue = number
	}

	return pageValue, pageSizeValue, nil
}

func parseScheduleTime(value string) (int, int, error) {
	parsed, err := time.Parse("15:04", value)
	if err != nil {
		return 0, 0, err
	}

	return parsed.Hour(), parsed.Minute(), nil
}

func apiWeekdayToGo(value int) (time.Weekday, error) {
	switch value {
	case 1:
		return time.Monday, nil
	case 2:
		return time.Tuesday, nil
	case 3:
		return time.Wednesday, nil
	case 4:
		return time.Thursday, nil
	case 5:
		return time.Friday, nil
	case 6:
		return time.Saturday, nil
	case 7:
		return time.Sunday, nil
	default:
		return 0, errors.New("weekday is out of range")
	}
}

func parseUUIDPath(request *http.Request, name string) (uuid.UUID, error) {
	return uuid.Parse(request.PathValue(name))
}
