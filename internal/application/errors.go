package application

type ErrorCode string

const (
	CodeInvalidRequest    ErrorCode = "INVALID_REQUEST"
	CodeUnauthorized      ErrorCode = "UNAUTHORIZED"
	CodeNotFound          ErrorCode = "NOT_FOUND"
	CodeRoomNotFound      ErrorCode = "ROOM_NOT_FOUND"
	CodeSlotNotFound      ErrorCode = "SLOT_NOT_FOUND"
	CodeSlotAlreadyBooked ErrorCode = "SLOT_ALREADY_BOOKED"
	CodeBookingNotFound   ErrorCode = "BOOKING_NOT_FOUND"
	CodeForbidden         ErrorCode = "FORBIDDEN"
	CodeScheduleExists    ErrorCode = "SCHEDULE_EXISTS"
	CodeInternalError     ErrorCode = "INTERNAL_ERROR"
)

type AppError struct {
	Code    ErrorCode
	Message string
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return string(e.Code)
}

func (e *AppError) Is(target error) bool {
	typedTarget, ok := target.(*AppError)
	if !ok {
		return false
	}

	return e.Code == typedTarget.Code
}

func newAppError(code ErrorCode, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

var (
	ErrInvalidRequest    = newAppError(CodeInvalidRequest, "invalid request")
	ErrUnauthorized      = newAppError(CodeUnauthorized, "unauthorized")
	ErrNotFound          = newAppError(CodeNotFound, "not found")
	ErrRoomNotFound      = newAppError(CodeRoomNotFound, "room not found")
	ErrSlotNotFound      = newAppError(CodeSlotNotFound, "slot not found")
	ErrSlotAlreadyBooked = newAppError(CodeSlotAlreadyBooked, "slot is already booked")
	ErrBookingNotFound   = newAppError(CodeBookingNotFound, "booking not found")
	ErrForbidden         = newAppError(CodeForbidden, "forbidden")
	ErrScheduleExists    = newAppError(CodeScheduleExists, "schedule for this room already exists and cannot be changed")
	ErrInternalError     = newAppError(CodeInternalError, "internal server error")
)
