package models

// Constants for context keys
const (
	GtipUserPkKey       = "gtip_user_pk" // User ID synchronized with GTIP userPk
	GtipUserTenantPKKey = "gtip_user_tenant_pk"
	GtipUserEmailKey    = "gtip_user_email"
	GtipUserRoleKey     = "gtipUserRole"
	GtipUserIDKey       = "gtipUserID"
	GtipUserTenantIDKey = "gtip_user_tenant_id"
)

// ResponseBody is the standard response format
type ResponseBody struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// NewSuccessResponse creates a new success response
func NewSuccessResponse(data interface{}, message string) ResponseBody {
	return ResponseBody{
		Code:    200,
		Message: message,
		Data:    data,
	}
}

// NewErrorResponse creates a new error response
func NewErrorResponse(code int, message, errorMsg string) ResponseBody {
	return ResponseBody{
		Code:    code,
		Message: message,
		Error:   errorMsg,
	}
}

// Pagination holds pagination information
type Pagination struct {
	Page       int `json:"page"`
	PageSize   int `json:"pageSize"`
	TotalRows  int `json:"totalRows"`
	TotalPages int `json:"totalPages"`
}

// PaginatedResponse represents a paginated API response
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
}

// ErrorCode holds common error codes
type ErrorCode string

const (
	UnauthorizedError     ErrorCode = "UNAUTHORIZED"
	UnauthorizedRoleError ErrorCode = "UNAUTHORIZED_ROLE"
	TokenRequiredError    ErrorCode = "TOKEN_REQUIRED"
	NotFoundError         ErrorCode = "NOT_FOUND"
	ValidationError       ErrorCode = "VALIDATION_ERROR"
	InternalServerError   ErrorCode = "INTERNAL_SERVER_ERROR"
	DatabaseError         ErrorCode = "DATABASE_ERROR"
	QuotaExceededError    ErrorCode = "QUOTA_EXCEEDED"
	InvalidRequestError   ErrorCode = "INVALID_REQUEST"
	ERPNextError          ErrorCode = "ERPNEXT_ERROR"
)

// Error maps for returning standard error messages
var errorMessages = map[ErrorCode]string{
	UnauthorizedError:     "Unauthorized access",
	UnauthorizedRoleError: "User does not have the required role",
	TokenRequiredError:    "Authentication token is required",
	NotFoundError:         "Resource not found",
	ValidationError:       "Validation error",
	InternalServerError:   "Internal server error",
	DatabaseError:         "Database error",
	QuotaExceededError:    "Quota exceeded",
	InvalidRequestError:   "Invalid request",
	ERPNextError:          "Error communicating with ERPNext",
}

// GetResponseErrorNamed returns a standard error response based on error code
func GetResponseErrorNamed(data interface{}, code ErrorCode) ResponseBody {
	return ResponseBody{
		Code:    400, // Default error code
		Message: errorMessages[code],
		Data:    data,
		Error:   string(code),
	}
}

// NewSuccessPaginatedResponse creates a new paginated success response
func NewSuccessPaginatedResponse(data interface{}, message string, page, pageSize int, totalRows int64) ResponseBody {
	totalPages := int(totalRows) / pageSize
	if int(totalRows)%pageSize > 0 {
		totalPages++
	}

	pagination := Pagination{
		Page:       page,
		PageSize:   pageSize,
		TotalRows:  int(totalRows),
		TotalPages: totalPages,
	}

	paginatedResponse := PaginatedResponse{
		Data:       data,
		Pagination: pagination,
	}

	return ResponseBody{
		Code:    200,
		Message: message,
		Data:    paginatedResponse,
	}
}
