package middleware

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"maagi/internal/modules/reporting/api/dto"
)

var (
	validate *validator.Validate
)

func init() {
	validate = validator.New()
	
	// Register custom validation functions
	validate.RegisterValidation("report_type", validateReportType)
	validate.RegisterValidation("report_category", validateReportCategory)
	validate.RegisterValidation("report_visibility", validateReportVisibility)
	validate.RegisterValidation("widget_type", validateWidgetType)
	validate.RegisterValidation("export_format", validateExportFormat)
}

// ValidationMiddleware provides request validation
func ValidationMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Next()
	})
}

// ValidateRequest validates a request struct and returns validation errors
func ValidateRequest(req interface{}) error {
	return validate.Struct(req)
}

// HandleValidationErrors converts validation errors to API response format
func HandleValidationErrors(c *gin.Context, err error) {
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		errors := make([]ValidationError, 0, len(validationErrors))
		
		for _, fieldError := range validationErrors {
			errors = append(errors, ValidationError{
				Field:   getJSONFieldName(fieldError),
				Tag:     fieldError.Tag(),
				Message: getValidationMessage(fieldError),
				Value:   fieldError.Value(),
			})
		}
		
		c.JSON(http.StatusBadRequest, dto.APIResponse{
			Success: false,
			Error: &dto.APIError{
				Code:    "validation_error",
				Message: "Request validation failed",
				Details: errors,
			},
		})
		return
	}
	
	// Handle other types of errors
	c.JSON(http.StatusBadRequest, dto.APIResponse{
		Success: false,
		Error: &dto.APIError{
			Code:    "validation_error",
			Message: err.Error(),
		},
	})
}

type ValidationError struct {
	Field   string      `json:"field"`
	Tag     string      `json:"tag"`
	Message string      `json:"message"`
	Value   interface{} `json:"value,omitempty"`
}

// getJSONFieldName extracts the JSON field name from validation error
func getJSONFieldName(fe validator.FieldError) string {
	// Use reflection to get the JSON tag
	field, ok := reflect.TypeOf(fe.StructNamespace()).Elem().FieldByName(fe.Field())
	if !ok {
		return fe.Field()
	}
	
	jsonTag := field.Tag.Get("json")
	if jsonTag == "" {
		return fe.Field()
	}
	
	// Handle json:",omitempty" format
	if commaIdx := strings.Index(jsonTag, ","); commaIdx != -1 {
		return jsonTag[:commaIdx]
	}
	
	return jsonTag
}

// getValidationMessage returns a human-readable validation message
func getValidationMessage(fe validator.FieldError) string {
	field := getJSONFieldName(fe)
	
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s", field, fe.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s", field, fe.Param())
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", field)
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, fe.Param())
	case "report_type":
		return fmt.Sprintf("%s must be a valid report type", field)
	case "report_category":
		return fmt.Sprintf("%s must be a valid report category", field)
	case "report_visibility":
		return fmt.Sprintf("%s must be a valid visibility setting", field)
	case "widget_type":
		return fmt.Sprintf("%s must be a valid widget type", field)
	case "export_format":
		return fmt.Sprintf("%s must be a valid export format", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}

// Custom validation functions

func validateReportType(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	validTypes := []string{"tabular", "chart", "dashboard", "custom"}
	
	for _, validType := range validTypes {
		if value == validType {
			return true
		}
	}
	return false
}

func validateReportCategory(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	validCategories := []string{"financial", "property", "listing", "rental", "maintenance", "user", "custom"}
	
	for _, validCategory := range validCategories {
		if value == validCategory {
			return true
		}
	}
	return false
}

func validateReportVisibility(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	validVisibilities := []string{"public", "private", "shared"}
	
	for _, validVisibility := range validVisibilities {
		if value == validVisibility {
			return true
		}
	}
	return false
}

func validateWidgetType(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	validTypes := []string{"metric", "chart", "table", "map", "gauge", "progress"}
	
	for _, validType := range validTypes {
		if value == validType {
			return true
		}
	}
	return false
}

func validateExportFormat(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	validFormats := []string{"json", "csv", "excel", "pdf"}
	
	for _, validFormat := range validFormats {
		if value == validFormat {
			return true
		}
	}
	return false
}

// RequestSizeMiddleware limits the size of incoming requests
func RequestSizeMiddleware(maxSize int64) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		if c.Request.ContentLength > maxSize {
			c.JSON(http.StatusRequestEntityTooLarge, dto.APIResponse{
				Success: false,
				Error: &dto.APIError{
					Code:    "request_too_large",
					Message: fmt.Sprintf("Request body too large. Maximum size is %d bytes", maxSize),
				},
			})
			c.Abort()
			return
		}
		
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSize)
		c.Next()
	})
}

// ContentTypeMiddleware ensures the request has the correct content type
func ContentTypeMiddleware(allowedTypes ...string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		if c.Request.Method == "GET" || c.Request.Method == "DELETE" {
			c.Next()
			return
		}
		
		contentType := c.GetHeader("Content-Type")
		if contentType == "" {
			c.JSON(http.StatusBadRequest, dto.APIResponse{
				Success: false,
				Error: &dto.APIError{
					Code:    "missing_content_type",
					Message: "Content-Type header is required",
				},
			})
			c.Abort()
			return
		}
		
		// Check if content type is allowed
		allowed := false
		for _, allowedType := range allowedTypes {
			if strings.HasPrefix(contentType, allowedType) {
				allowed = true
				break
			}
		}
		
		if !allowed {
			c.JSON(http.StatusUnsupportedMediaType, dto.APIResponse{
				Success: false,
				Error: &dto.APIError{
					Code:    "unsupported_media_type",
					Message: fmt.Sprintf("Content-Type must be one of: %s", strings.Join(allowedTypes, ", ")),
				},
			})
			c.Abort()
			return
		}
		
		c.Next()
	})
}

// ValidateAndBind validates and binds request data to a struct
func ValidateAndBind(c *gin.Context, obj interface{}) error {
	// Bind the request data
	if err := c.ShouldBind(obj); err != nil {
		HandleValidationErrors(c, err)
		return err
	}
	
	// Validate the bound data
	if err := ValidateRequest(obj); err != nil {
		HandleValidationErrors(c, err)
		return err
	}
	
	return nil
}

// ValidateQueryParams validates query parameters
func ValidateQueryParams(c *gin.Context, obj interface{}) error {
	// Bind query parameters
	if err := c.ShouldBindQuery(obj); err != nil {
		HandleValidationErrors(c, err)
		return err
	}
	
	// Validate the bound data
	if err := ValidateRequest(obj); err != nil {
		HandleValidationErrors(c, err)
		return err
	}
	
	return nil
}

// ValidateJSON validates JSON request body
func ValidateJSON(c *gin.Context, obj interface{}) error {
	// Bind JSON data
	if err := c.ShouldBindJSON(obj); err != nil {
		HandleValidationErrors(c, err)
		return err
	}
	
	// Validate the bound data
	if err := ValidateRequest(obj); err != nil {
		HandleValidationErrors(c, err)
		return err
	}
	
	return nil
}