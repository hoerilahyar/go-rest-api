package response

// ErrorCode represents application error codes
type ErrorCode string

const (
	// Success
	// Success ErrorCode = "SUCCESS"

	// General errors (0001-0099)
	ErrInternalServer   ErrorCode = "ERR_0001"
	ErrBadRequest       ErrorCode = "ERR_0002"
	ErrUnauthorized     ErrorCode = "ERR_0003"
	ErrForbidden        ErrorCode = "ERR_0004"
	ErrNotFound         ErrorCode = "ERR_0005"
	ErrValidationFailed ErrorCode = "ERR_0006"
	ErrDuplicateData    ErrorCode = "ERR_0007"
	ErrDataNotFound     ErrorCode = "ERR_0008"
	ErrInvalidJSON      ErrorCode = "ERR_0009"
	ErrTimeout          ErrorCode = "ERR_0010"

	// Auth errors (0100-0199)
	ErrInvalidCredentials ErrorCode = "ERR_0100"
	ErrTokenExpired       ErrorCode = "ERR_0101"
	ErrTokenInvalid       ErrorCode = "ERR_0102"
	ErrTokenRequired      ErrorCode = "ERR_0103"
	ErrInvalidTokenFormat ErrorCode = "ERR_0104"
	ErrUserAlreadyExists  ErrorCode = "ERR_0105"
	ErrUserNotFound       ErrorCode = "ERR_0106"
	ErrPasswordTooWeak    ErrorCode = "ERR_0107"
	ErrAccountLocked      ErrorCode = "ERR_0108"

	// User errors (0200-0299)
	ErrUserCreateFailed ErrorCode = "ERR_0200"
	ErrUserUpdateFailed ErrorCode = "ERR_0201"
	ErrUserDeleteFailed ErrorCode = "ERR_0202"
	ErrUserAccessDenied ErrorCode = "ERR_0203"
	ErrInvalidUserID    ErrorCode = "ERR_0204"

	// Role & Permission errors (0300-0399)
	ErrRoleNotFound            ErrorCode = "ERR_0300"
	ErrInsufficientPermissions ErrorCode = "ERR_0301"
	ErrInvalidRole             ErrorCode = "ERR_0302"
	ErrRoleAlreadyExists       ErrorCode = "ERR_0303"

	// Database errors (0400-0499)
	ErrDBConnection     ErrorCode = "ERR_0400"
	ErrDBQuery          ErrorCode = "ERR_0401"
	ErrDBInsert         ErrorCode = "ERR_0402"
	ErrDBUpdate         ErrorCode = "ERR_0403"
	ErrDBDelete         ErrorCode = "ERR_0404"
	ErrDBRecordNotFound ErrorCode = "ERR_0405"
)

// ErrorMessage returns the human readable message for error codes
func (ec ErrorCode) ErrorMessage() string {
	messages := map[ErrorCode]string{
		// General errors
		ErrInternalServer:   "Internal server error",
		ErrBadRequest:       "Bad request",
		ErrUnauthorized:     "Unauthorized access",
		ErrForbidden:        "Access forbidden",
		ErrNotFound:         "Resource not found",
		ErrValidationFailed: "Validation failed",
		ErrDuplicateData:    "Data already exists",
		ErrDataNotFound:     "Data not found",
		ErrInvalidJSON:      "Invalid JSON format",
		ErrTimeout:          "Request timeout",

		// Auth errors
		ErrInvalidCredentials: "Invalid email or password",
		ErrTokenExpired:       "Token has expired",
		ErrTokenInvalid:       "Invalid token",
		ErrTokenRequired:      "Token is required",
		ErrInvalidTokenFormat: "Invalid token format",
		ErrUserAlreadyExists:  "User already exists",
		ErrUserNotFound:       "User not found",
		ErrPasswordTooWeak:    "Password is too weak",
		ErrAccountLocked:      "Account is locked",

		// User errors
		ErrUserCreateFailed: "Failed to create user",
		ErrUserUpdateFailed: "Failed to update user",
		ErrUserDeleteFailed: "Failed to delete user",
		ErrUserAccessDenied: "Access denied for user",
		ErrInvalidUserID:    "Invalid user ID",

		// Role & Permission errors
		ErrRoleNotFound:            "Role not found",
		ErrInsufficientPermissions: "Insufficient permissions",
		ErrInvalidRole:             "Invalid role",
		ErrRoleAlreadyExists:       "Role already exists",

		// Database errors
		ErrDBConnection:     "Database connection error",
		ErrDBQuery:          "Database query error",
		ErrDBInsert:         "Database insert error",
		ErrDBUpdate:         "Database update error",
		ErrDBDelete:         "Database delete error",
		ErrDBRecordNotFound: "Database record not found",
	}

	if msg, exists := messages[ec]; exists {
		return msg
	}
	return "Unknown error"
}

// HTTPStatus returns the appropriate HTTP status code for error codes
func (ec ErrorCode) HTTPStatus() int {
	statusMap := map[ErrorCode]int{
		// General errors
		ErrInternalServer:   500,
		ErrBadRequest:       400,
		ErrUnauthorized:     401,
		ErrForbidden:        403,
		ErrNotFound:         404,
		ErrValidationFailed: 422,
		ErrDuplicateData:    409,
		ErrDataNotFound:     404,
		ErrInvalidJSON:      400,
		ErrTimeout:          408,

		// Auth errors
		ErrInvalidCredentials: 401,
		ErrTokenExpired:       401,
		ErrTokenInvalid:       401,
		ErrTokenRequired:      401,
		ErrInvalidTokenFormat: 401,
		ErrUserAlreadyExists:  409,
		ErrUserNotFound:       404,
		ErrPasswordTooWeak:    400,
		ErrAccountLocked:      423,

		// User errors
		ErrUserCreateFailed: 500,
		ErrUserUpdateFailed: 500,
		ErrUserDeleteFailed: 500,
		ErrUserAccessDenied: 403,
		ErrInvalidUserID:    400,

		// Role & Permission errors
		ErrRoleNotFound:            404,
		ErrInsufficientPermissions: 403,
		ErrInvalidRole:             400,
		ErrRoleAlreadyExists:       409,

		// Database errors
		ErrDBConnection:     500,
		ErrDBQuery:          500,
		ErrDBInsert:         500,
		ErrDBUpdate:         500,
		ErrDBDelete:         500,
		ErrDBRecordNotFound: 404,
	}

	if status, exists := statusMap[ec]; exists {
		return status
	}
	return 500
}
