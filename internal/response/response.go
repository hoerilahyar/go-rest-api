package response

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// BaseResponse represents the standard API response structure
type BaseResponse struct {
	Success   bool        `json:"success"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	ErrorCode ErrorCode   `json:"error_code,omitempty"`
	Error     string      `json:"error,omitempty"`
	Timestamp int64       `json:"timestamp"`
}

// PaginationResponse represents paginated data response
type PaginationResponse struct {
	BaseResponse
	Pagination *PaginationData `json:"pagination,omitempty"`
}

// PaginationData contains pagination metadata
type PaginationData struct {
	CurrentPage  int   `json:"current_page"`
	TotalPages   int   `json:"total_pages"`
	TotalRecords int64 `json:"total_records"`
	PerPage      int   `json:"per_page"`
	HasNext      bool  `json:"has_next"`
	HasPrev      bool  `json:"has_prev"`
}

// PaginationRequest represents pagination query parameters
type PaginationRequest struct {
	Page    int `form:"page,default=1" json:"page"`
	PerPage int `form:"per_page,default=10" json:"per_page"`
}

// Success sends a successful response
func Success(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, BaseResponse{
		Success:   true,
		Message:   message,
		Data:      data,
		Timestamp: getCurrentTimestamp(),
	})
}

// SuccessWithPagination sends a successful response with pagination
func SuccessWithPagination(c *gin.Context, message string, data interface{}, pagination *PaginationData) {
	c.JSON(http.StatusOK, PaginationResponse{
		BaseResponse: BaseResponse{
			Success:   true,
			Message:   message,
			Data:      data,
			Timestamp: getCurrentTimestamp(),
		},
		Pagination: pagination,
	})
}

// Error sends an error response
func Error(c *gin.Context, errorCode ErrorCode, err error) {
	statusCode := errorCode.HTTPStatus()

	errorMsg := ""
	if err != nil {
		errorMsg = err.Error()
	}

	c.JSON(statusCode, BaseResponse{
		Success:   false,
		Message:   errorCode.ErrorMessage(),
		ErrorCode: errorCode,
		Error:     errorMsg,
		Timestamp: getCurrentTimestamp(),
	})
}

// ErrorWithMessage sends an error response with custom message
func ErrorWithMessage(c *gin.Context, errorCode ErrorCode, message string, err error) {
	statusCode := errorCode.HTTPStatus()

	errorMsg := ""
	if err != nil {
		errorMsg = err.Error()
	}

	c.JSON(statusCode, BaseResponse{
		Success:   false,
		Message:   message,
		ErrorCode: errorCode,
		Error:     errorMsg,
		Timestamp: getCurrentTimestamp(),
	})
}

// Created sends a 201 Created response
func Created(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusCreated, BaseResponse{
		Success:   true,
		Message:   message,
		Data:      data,
		Timestamp: getCurrentTimestamp(),
	})
}

// NoContent sends a 204 No Content response
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// BadRequest sends a 400 Bad Request response
func BadRequest(c *gin.Context, err error) {
	Error(c, ErrBadRequest, err)
}

// Unauthorized sends a 401 Unauthorized response
func Unauthorized(c *gin.Context, err error) {
	Error(c, ErrUnauthorized, err)
}

// Forbidden sends a 403 Forbidden response
func Forbidden(c *gin.Context, err error) {
	Error(c, ErrForbidden, err)
}

// NotFound sends a 404 Not Found response
func NotFound(c *gin.Context, err error) {
	Error(c, ErrNotFound, err)
}

// InternalServerError sends a 500 Internal Server Error response
func InternalServerError(c *gin.Context, err error) {
	Error(c, ErrInternalServer, err)
}

// ValidationError sends a 422 Validation Error response
func ValidationError(c *gin.Context, err error) {
	Error(c, ErrValidationFailed, err)
}

// CalculatePagination calculates pagination data
func CalculatePagination(totalRecords int64, page, perPage int) *PaginationData {
	if perPage <= 0 {
		perPage = 10
	}
	if page <= 0 {
		page = 1
	}

	totalPages := int((totalRecords + int64(perPage) - 1) / int64(perPage))
	if totalPages == 0 {
		totalPages = 1
	}

	hasNext := page < totalPages
	hasPrev := page > 1

	return &PaginationData{
		CurrentPage:  page,
		TotalPages:   totalPages,
		TotalRecords: totalRecords,
		PerPage:      perPage,
		HasNext:      hasNext,
		HasPrev:      hasPrev,
	}
}

// getCurrentTimestamp returns current timestamp in milliseconds
func getCurrentTimestamp() int64 {
	return time.Now().UnixMilli()
}
