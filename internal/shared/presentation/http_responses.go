package presentation

import (
	"encoding/json"
	"net/http"

	"github.com/go-playground/validator/v10"
)

// WriteErrorResponse writes a standardized error response
func WriteErrorResponse(w http.ResponseWriter, statusCode int, message string, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := APIErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: message,
	}

	if err != nil {
		response.Details = err.Error()
	}

	json.NewEncoder(w).Encode(response)
}

// WriteSuccessResponse writes a standardized success response
func WriteSuccessResponse(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := SuccessResponse{
		Success: true,
		Message: message,
		Data:    data,
	}

	json.NewEncoder(w).Encode(response)
}

// WriteValidationErrorResponse writes a validation error response
func WriteValidationErrorResponse(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)

	var validationErrors []string
	if validatorErrs, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validatorErrs {
			validationErrors = append(validationErrors, e.Error())
		}
	} else {
		validationErrors = append(validationErrors, err.Error())
	}

	response := APIErrorResponse{
		Error:   "Validation Failed",
		Message: "Request validation failed",
		Details: validationErrors,
		Code:    "VALIDATION_ERROR",
	}

	json.NewEncoder(w).Encode(response)
}

// WriteNotFoundResponse writes a not found error response
func WriteNotFoundResponse(w http.ResponseWriter, message string) {
	WriteErrorResponse(w, http.StatusNotFound, message, nil)
}

// WriteInternalErrorResponse writes an internal server error response
func WriteInternalErrorResponse(w http.ResponseWriter, message string, err error) {
	WriteErrorResponse(w, http.StatusInternalServerError, message, err)
}

// WriteUnauthorizedResponse writes an unauthorized error response
func WriteUnauthorizedResponse(w http.ResponseWriter, message string) {
	WriteErrorResponse(w, http.StatusUnauthorized, message, nil)
}

// WriteForbiddenResponse writes a forbidden error response
func WriteForbiddenResponse(w http.ResponseWriter, message string) {
	WriteErrorResponse(w, http.StatusForbidden, message, nil)
}

// WriteConflictResponse writes a conflict error response
func WriteConflictResponse(w http.ResponseWriter, message string, err error) {
	WriteErrorResponse(w, http.StatusConflict, message, err)
}