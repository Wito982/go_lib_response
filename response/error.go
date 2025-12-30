package response

import (
	"encoding/json"
	"net/http"
)

type ErrorResponse struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
}

func BadRequest(msg string) Response {
	return errors(msg, http.StatusBadRequest)
}

func Unauthorized(msg string) Response {
	return errors(msg, http.StatusUnauthorized)
}

func Forbidden(msg string) Response {
	return errors(msg, http.StatusForbidden)
}

func NotFound(msg string) Response {
	return errors(msg, http.StatusNotFound)
}

func Conflict(msg string) Response {
	return errors(msg, http.StatusConflict)
}

func UnprocessableEntity(msg string) Response {
	return errors(msg, http.StatusUnprocessableEntity)
}

func TooManyRequests(msg string) Response {
	return errors(msg, http.StatusTooManyRequests)
}

func InternalServerError(msg string) Response {
	return errors(msg, http.StatusInternalServerError)
}

func errors(msg string, status int) Response {
	return &ErrorResponse{
		Message: msg,
		Status:  status,
	}
}

func (e *ErrorResponse) StatusCode() int {
	return e.Status
}

func (e *ErrorResponse) GetBody() ([]byte, error) {
	return json.Marshal(e)
}

func (e *ErrorResponse) Error() string {
	return e.Message
}

func (e *ErrorResponse) GetData() interface{} {
	return nil
}
