package presentation

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIResponse is an alias for SuccessResponse used in swagger annotations
type APIResponse = SuccessResponse

// Response is an alias for SuccessResponse used in swagger annotations
type Response = SuccessResponse

// APISuccessResponse is an alias for SuccessResponse used in swagger annotations
type APISuccessResponse = SuccessResponse

// APIErrorResponse represents a standardized error response
type APIErrorResponse struct {
	Error   string      `json:"error"`
	Message string      `json:"message,omitempty"`
	Details interface{} `json:"details,omitempty"`
	Code    string      `json:"code,omitempty"`
}

// SuccessResponse represents a standardized success response
type SuccessResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}


// PaginatedResponse represents a paginated response
type PaginatedResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data"`
	Total   int64       `json:"total"`
	Limit   int         `json:"limit"`
	Offset  int         `json:"offset"`
}

// ListResponse represents a list response  
type ListResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data"`
	Count   int         `json:"count"`
}

// SendErrorResponse sends a standardized error response
func SendErrorResponse(c *gin.Context, statusCode int, message string, err error) {
	response := APIErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: message,
	}

	if err != nil {
		response.Details = err.Error()
	}

	c.JSON(statusCode, response)
}

// SendErrorResponseWithCode sends a standardized error response with an error code
func SendErrorResponseWithCode(c *gin.Context, statusCode int, code string, message string, err error) {
	response := APIErrorResponse{
		Error:   http.StatusText(statusCode),
		Code:    code,
		Message: message,
	}

	if err != nil {
		response.Details = err.Error()
	}

	c.JSON(statusCode, response)
}

// SendErrorResponseWithDetails sends a standardized error response with structured details
func SendErrorResponseWithDetails(c *gin.Context, statusCode int, code string, message string, details interface{}) {
	response := APIErrorResponse{
		Error:   http.StatusText(statusCode),
		Code:    code,
		Message: message,
		Details: details,
	}

	c.JSON(statusCode, response)
}

// SendSuccessResponse sends a standardized success response
func SendSuccessResponse(c *gin.Context, statusCode int, message string, data interface{}) {
	response := SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
	}

	c.JSON(statusCode, response)
}

// SendBulkResponse writes a fan-out/per-item response with the appropriate
// aggregate HTTP status. The body shape (success / code / message / data) is
// uniform across the three outcomes so callers can rely on data.results[]
// regardless of status.
//
//   - allSucceeded → 200 OK,    success=true
//   - mixed        → 207 MS,    success=true  (caller must inspect results[])
//   - allFailed    → 400 BR,    success=false, code=failCode
//
// successCount and failureCount are pulled from the service response.
// successMsg / mixedMsg / failMsg are the human-readable lines for each
// outcome; failCode is the error_code emitted when every item failed.
func SendBulkResponse(c *gin.Context, successCount, failureCount int, successMsg, mixedMsg, failMsg, failCode string, data interface{}) {
	switch {
	case failureCount == 0:
		c.JSON(http.StatusOK, SuccessResponse{Success: true, Message: successMsg, Data: data})
	case successCount == 0:
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"code":    failCode,
			"message": failMsg,
			"data":    data,
		})
	default:
		c.JSON(http.StatusMultiStatus, gin.H{
			"success": true,
			"message": mixedMsg,
			"data":    data,
		})
	}
}

// ErrorResponse sends a standardized error response (for backward compatibility)  
func ErrorResponse(c *gin.Context, statusCode int, message string, err error) {
	response := APIErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: message,
	}

	if err != nil {
		response.Details = err.Error()
	}

	c.JSON(statusCode, response)
}

// ValidationErrorResponse sends a validation error response
func ValidationErrorResponse(c *gin.Context, validationErrors interface{}) {
	response := APIErrorResponse{
		Error:   "Validation Failed",
		Message: "Request validation failed",
		Details: validationErrors,
		Code:    "VALIDATION_ERROR",
	}

	c.JSON(http.StatusBadRequest, response)
}

// HandleError sends a standardized error response (alias for SendErrorResponse)
func HandleError(c *gin.Context, statusCode int, message string, err error) {
	SendErrorResponse(c, statusCode, message, err)
}

// HandleSuccess sends a standardized success response (alias for SendSuccessResponse)
func HandleSuccess(c *gin.Context, statusCode int, message string, data interface{}) {
	SendSuccessResponse(c, statusCode, message, data)
}

// HandleValidationError sends a validation error response (alias for ValidationErrorResponse)
func HandleValidationError(c *gin.Context, err error) {
	ValidationErrorResponse(c, err.Error())
}