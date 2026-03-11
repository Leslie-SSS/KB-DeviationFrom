package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorCode represents an API error code
type ErrorCode struct {
	Code       int
	Message    string
	HTTPStatus int
}

// Standard error codes
var (
	// Success
	ErrOK = ErrorCode{Code: 0, Message: "success", HTTPStatus: http.StatusOK}

	// Parameter errors (10000-10999)
	ErrSymbolInvalid    = ErrorCode{Code: 10001, Message: "Invalid symbol format", HTTPStatus: http.StatusBadRequest}
	ErrIntervalInvalid  = ErrorCode{Code: 10002, Message: "Invalid interval", HTTPStatus: http.StatusBadRequest}
	ErrParamMissing     = ErrorCode{Code: 10003, Message: "Required parameter missing", HTTPStatus: http.StatusBadRequest}
	ErrParamOutOfRange  = ErrorCode{Code: 10004, Message: "Parameter out of range", HTTPStatus: http.StatusBadRequest}

	// Business errors (20000-20999)
	ErrNoData           = ErrorCode{Code: 20001, Message: "No data available", HTTPStatus: http.StatusNotFound}
	ErrAnalysisFailed   = ErrorCode{Code: 20002, Message: "Analysis failed", HTTPStatus: http.StatusInternalServerError}
	ErrSymbolNotFound   = ErrorCode{Code: 20003, Message: "Symbol not found", HTTPStatus: http.StatusNotFound}

	// Data source errors (30000-30999)
	ErrBinanceUnavailable = ErrorCode{Code: 30001, Message: "Binance API unavailable", HTTPStatus: http.StatusBadGateway}
	ErrRateLimited        = ErrorCode{Code: 30002, Message: "Rate limited by data source", HTTPStatus: http.StatusTooManyRequests}
	ErrDataFetchFailed    = ErrorCode{Code: 30003, Message: "Failed to fetch data", HTTPStatus: http.StatusBadGateway}

	// System errors (40000-40999)
	ErrInternal          = ErrorCode{Code: 40001, Message: "Internal server error", HTTPStatus: http.StatusInternalServerError}
	ErrServiceUnavailable = ErrorCode{Code: 40002, Message: "Service unavailable", HTTPStatus: http.StatusServiceUnavailable}
	ErrPythonUnavailable = ErrorCode{Code: 40003, Message: "Python service unavailable", HTTPStatus: http.StatusServiceUnavailable}
)

// Response represents a standard API response
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
	Error   *ErrorDetail `json:"error,omitempty"`
}

// Meta contains pagination and metadata
type Meta struct {
	Page      int   `json:"page,omitempty"`
	Limit     int   `json:"limit,omitempty"`
	Total     int64 `json:"total,omitempty"`
	Timestamp int64 `json:"timestamp"`
}

// ErrorDetail contains error details
type ErrorDetail struct {
	Error   string                 `json:"error"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// SuccessResponse creates a success response
func SuccessResponse(data interface{}) Response {
	return Response{
		Code:    ErrOK.Code,
		Message: ErrOK.Message,
		Data:    data,
	}
}

// SuccessResponseWithMeta creates a success response with metadata
func SuccessResponseWithMeta(data interface{}, meta *Meta) Response {
	return Response{
		Code:    ErrOK.Code,
		Message: ErrOK.Message,
		Data:    data,
		Meta:    meta,
	}
}

// ErrorResponse creates an error response
func ErrorResponse(err ErrorCode) Response {
	return Response{
		Code:    err.Code,
		Message: err.Message,
		Error: &ErrorDetail{
			Error: http.StatusText(err.HTTPStatus),
		},
	}
}

// ErrorResponseWithDetails creates an error response with details
func ErrorResponseWithDetails(err ErrorCode, details map[string]interface{}) Response {
	return Response{
		Code:    err.Code,
		Message: err.Message,
		Error: &ErrorDetail{
			Error:   http.StatusText(err.HTTPStatus),
			Details: details,
		},
	}
}

// SendError sends an error response
func SendError(c *gin.Context, err ErrorCode) {
	c.JSON(err.HTTPStatus, ErrorResponse(err))
}

// SendErrorWithDetails sends an error response with details
func SendErrorWithDetails(c *gin.Context, err ErrorCode, details map[string]interface{}) {
	c.JSON(err.HTTPStatus, ErrorResponseWithDetails(err, details))
}

// SendSuccess sends a success response
func SendSuccess(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, SuccessResponse(data))
}
