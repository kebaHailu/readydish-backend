package dto

// Common Response DTOs
type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
}

type ErrorResponse struct {
	Success bool              `json:"success"`
	Error   string            `json:"error"`
	Errors  map[string]string `json:"errors,omitempty"`
}

func NewSuccessResponse(data interface{}, message string) *SuccessResponse {
	return &SuccessResponse{
		Success: true,
		Data:    data,
		Message: message,
	}
}

func NewErrorResponse(error string, errors map[string]string) *ErrorResponse {
	return &ErrorResponse{
		Success: false,
		Error:   error,
		Errors:  errors,
	}
}
