// common/errors/errors.go
package errors

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"unicode"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var (
	// ----------------------------------------------------------------------
	// Authentication & Authorization Errors

	// ErrUnauthorized indicates that authentication is required or failed.
	ErrUnauthorized = New("E-10000", http.StatusUnauthorized, "unauthorized")
	// ErrInvalidCredentials indicates incorrect username or password.
	ErrInvalidCredentials = New("E-10001", http.StatusBadRequest, "invalid username or password")
	// ErrForbidden indicates the user does not have permission to access this resource.
	ErrForbidden = New("E-10002", http.StatusForbidden, "forbidden: insufficient permission")
	// ErrTokenExpired indicates that the authentication token has expired.
	ErrTokenExpired = New("E-10003", http.StatusUnauthorized, "token expired")
	// ErrInvalidToken indicates that the token provided is invalid.
	ErrInvalidToken = New("E-10004", http.StatusUnauthorized, "invalid token")

	// ----------------------------------------------------------------------
	// User-related Errors

	// ErrUserNotFound indicates that a user could not be found.
	ErrUserNotFound = New("E-20001", http.StatusNotFound, "user not found")
	// ErrUserAlreadyExists indicates that the user already exists.
	ErrUserAlreadyExists = New("E-20002", http.StatusBadRequest, "user already exists")

	// ----------------------------------------------------------------------
	// Validation Errors

	// ErrInvalidArgument indicates that an invalid argument was provided.
	ErrInvalidArgument = New("E-30001", http.StatusBadRequest, "invalid argument")
	// ErrInvalidUUID indicates that a UUID is in an invalid format.
	ErrInvalidUUID = New("E-30002", http.StatusBadRequest, "invalid UUID format")
	// ErrPasswordMismatch indicates that password confirmation does not match.
	ErrPasswordMismatch = New("E-30003", http.StatusBadRequest, "password confirmation does not match")
	// ErrOTPMismatch indicates that the provided OTP code is invalid or mismatched.
	ErrOTPMismatch = New("E-30004", http.StatusBadRequest, "OTP mismatch")
	// ErrMissingRequiredField indicates that a required field was not provided.
	ErrMissingRequiredField = New("E-30005", http.StatusBadRequest, "missing required field")
	// ErrInvalidPagination indicates that pagination parameters are invalid.
	ErrInvalidPagination = New("E-30006", http.StatusBadRequest, "invalid pagination parameters")

	// ----------------------------------------------------------------------
	// Resource Errors

	// ErrRecordNotFound indicates that a database record was not found.
	ErrRecordNotFound = New("E-40001", http.StatusBadRequest, "record not found")
	// ErrAlreadyExists indicates that a resource already exists.
	ErrAlreadyExists = New("E-40002", http.StatusBadRequest, "already exists")
	// ErrConflict indicates a conflict with the current state of the resource (e.g., duplicate or versioning).
	ErrConflict = New("E-40003", http.StatusConflict, "resource conflict")
	// ErrLinkExpired indicates share link was expired
	ErrLinkExpired = New("E-40004", http.StatusBadRequest, "link expired")
	// ErrLinkDoesntExists indicates share link doesn't exist
	ErrLinkDoesntExists = New("E-40004", http.StatusBadRequest, "link doesn't exists")

	// ----------------------------------------------------------------------
	// Cloud & Storage Errors

	// ErrFailedUploadCloud indicates failure to upload to cloud storage.
	ErrFailedUploadCloud = New("E-50001", http.StatusBadRequest, "failed to upload to cloud storage")
	// ErrFailedPresignedURL indicates failure to generate a presigned URL.
	ErrFailedPresignedURL = New("E-50002", http.StatusBadRequest, "failed to generate presigned URL")
	// ErrExternalServiceUnavailable indicates that an external service (e.g., S3, GCS) is unavailable.
	ErrExternalServiceUnavailable = New("E-50003", http.StatusServiceUnavailable, "external service unavailable")

	// ----------------------------------------------------------------------
	// Parsing & Formatting Errors

	// ErrFailedFormatTime indicates an invalid date/time format.
	ErrFailedFormatTime = New("E-60001", http.StatusBadRequest, "invalid date/time format")
	// ErrJSONDecoding indicates a failure to parse or decode JSON.
	ErrJSONDecoding = New("E-60002", http.StatusBadRequest, "failed to decode JSON")
	// ErrParsingFailed indicates a general parsing or conversion failure.
	ErrParsingFailed = New("E-60003", http.StatusBadRequest, "failed to parse input data")

	// ----------------------------------------------------------------------
	// Request & Network Errors

	// ErrRequestTimeout indicates the request timed out.
	ErrRequestTimeout = New("E-70001", http.StatusRequestTimeout, "request timeout")
	// ErrTooManyRequests indicates the client has sent too many requests in a given amount of time.
	ErrTooManyRequests = New("E-70002", http.StatusTooManyRequests, "too many requests")
	// ErrBadRequest indicates a malformed or invalid HTTP request.
	ErrBadRequest = New("E-70003", http.StatusBadRequest, "bad request")

	// ----------------------------------------------------------------------
	// Course & Quiz Errors

	// ErrQuizNotFound indicates that a quiz could not be found.
	ErrQuizNotFound = New("E-80001", http.StatusNotFound, "quiz not found")
	// ErrQuizAlreadyExists indicates that the quiz already exists.
	ErrQuizAlreadyExists = New("E-80002", http.StatusBadRequest, "quiz already exists")
	// ErrQuizNoQuestions indicates that a quiz has no questions.
	ErrQuizNoQuestions = New("E-80003", http.StatusBadRequest, "quiz has no questions")
	// ErrQuizNotAllowed indicates that the quiz does not allow attempts.
	ErrQuizNotAllowed = New("E-80004", http.StatusBadRequest, "quiz does not allow attempts")
	// ErrMaxAttemptsReached indicates that the maximum number of attempts has been reached.
	ErrMaxAttemptsReached = New("E-80005", http.StatusBadRequest, "maximum attempts reached")
	// ErrAttemptNotInProgress indicates that an attempt is not in progress.
	ErrAttemptNotInProgress = New("E-80006", http.StatusBadRequest, "attempt is not in progress")
	// ErrTimeLimitExceeded indicates that the time limit for the quiz has been exceeded.
	ErrTimeLimitExceeded = New("E-80007", http.StatusBadRequest, "time limit exceeded")
	// ErrInvalidQuestionType indicates an invalid question type was provided.
	ErrInvalidQuestionType = New("E-80008", http.StatusBadRequest, "invalid question type")
	// ErrQuizNoPoints indicates that a quiz must have at least 1 point.
	ErrQuizNoPoints = New("E-80009", http.StatusBadRequest, "quiz must have at least 1 point")
	// ErrInvalidPassingScore indicates that the passing score exceeds total points.
	ErrInvalidPassingScore = New("E-80010", http.StatusBadRequest, "passing score cannot exceed total points")
	// ErrInvalidTimeLimit indicates that the time limit is invalid.
	ErrInvalidTimeLimit = New("E-80011", http.StatusBadRequest, "time limit must be at least 1 minute")
	// ErrInvalidDifficulty indicates an invalid difficulty level.
	ErrInvalidDifficulty = New("E-80012", http.StatusBadRequest, "difficulty must be one of: easy, medium, hard")
	// ErrOptionsRequired indicates that options are required for certain question types.
	ErrOptionsRequired = New("E-80013", http.StatusBadRequest, "options are required for multiple choice and true/false questions")
	// ErrNoCorrectOption indicates that no correct option was provided.
	ErrNoCorrectOption = New("E-80014", http.StatusBadRequest, "at least one option must be correct")
	// ErrOptionsNotAllowed indicates that options are not allowed for certain question types.
	ErrOptionsNotAllowed = New("E-80015", http.StatusBadRequest, "options are not allowed for this question type")
	// ErrStudyCaseRequired indicates that a study case ID is required.
	ErrStudyCaseRequired = New("E-80016", http.StatusBadRequest, "study_case_id is required for study case questions")
	// ErrSelectedOptionRequired indicates that a selected option is required.
	ErrSelectedOptionRequired = New("E-80017", http.StatusBadRequest, "selected_option_id is required for multiple choice questions")
	// ErrInvalidOption indicates that the selected option does not belong to the question.
	ErrInvalidOption = New("E-80018", http.StatusBadRequest, "selected option does not belong to this question")
	// ErrAnswerTextRequired indicates that an answer text is required.
	ErrAnswerTextRequired = New("E-80019", http.StatusBadRequest, "answer_text is required for text questions")
	// ErrAnswerFileRequired indicates that an answer file URL is required.
	ErrAnswerFileRequired = New("E-80020", http.StatusBadRequest, "answer_file_url is required for file upload questions")

	// ----------------------------------------------------------------------
	// Circle Errors

	// ErrInvalidCircleType indicates that circle type is invalid
	ErrInvalidCircleType = New("E-110001", http.StatusBadRequest, "invalid circle type")
	// ErrInvalidChannelType indicates that channel type is invalid
	ErrInvalidChannelType = New("E-110002", http.StatusBadRequest, "invalid channel type")
	// ErrCircleNotFound indicates that channel type is not found
	ErrCircleNotFound = New("E-110003", http.StatusBadRequest, "circle not found")
	// ErrCategoryNotFound indicates that channel category is not found
	ErrCategoryNotFound = New("E-110004", http.StatusBadRequest, "category not found")
	// ErrFailedToGetRemainingCategories indicates that failed to get remaining categories
	ErrFailedToGetRemainingCategories = New("E-110005", http.StatusBadRequest, "failed to get remaining categories")
	// ErrFailedToBulkUpdateCategoryPositions indicates that failed to bulk update category positions
	ErrFailedToBulkUpdateCategoryPositions = New("E-110006", http.StatusBadRequest, "failed to bulk update category positions")
	// ErrChannelNotFound indicates that channel is not found on the database
	ErrChannelNotFound = New("E-110003", http.StatusBadRequest, "channel not found")

	// ----------------------------------------------------------------------
	// System Errors

	// ErrInternal indicates an internal server error.
	ErrInternal = New("E-90001", http.StatusInternalServerError, "internal server error")
	// ErrDatabase indicates a failure in database operation.
	ErrDatabase = New("E-90002", http.StatusInternalServerError, "database operation failed")
	// ErrConfig indicates a configuration-related error.
	ErrConfig = New("E-90003", http.StatusInternalServerError, "invalid or missing configuration")
	// ErrAPIDeprecated indicates API endpoint has been deprecated
	ErrAPIDeprecated = New("E-90004", http.StatusForbidden, "this version of api is deprecated. please use another version.")
	// ErrInvalidRoute indicates invalid API route
	ErrInvalidRoute = New("E-90005", http.StatusBadRequest, "invalid route")
	// ErrUnknown indicates an unknown or unexpected error occurred.
	ErrUnknown = New("E-99999", http.StatusInternalServerError, "unknown error")
)

// AppError represents a standardized application error with code, HTTP status, and message.
type AppError struct {
	Code       string `json:"code"`
	HTTPStatus int    `json:"-"`
	Message    string `json:"message"`
	Err        error  `json:"-"`
}

// AppErrorResponse defines the structure for standardized JSON error responses.
type AppErrorResponse struct {
	Code      int                    `json:"code"`
	ErrorCode string                 `json:"error_code"`
	Message   string                 `json:"message"`
	Data      map[string]interface{} `json:"data"`
	Debug     string                 `json:"debug,omitempty"`
}

// Error implements the error interface.
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// Unwrap allows errors.Is / errors.As compatibility.
func (e *AppError) Unwrap() error { return e.Err }

// New creates a new base AppError instance.
func New(code string, httpStatus int, msg string) *AppError {
	return &AppError{
		Code:       code,
		HTTPStatus: httpStatus,
		Message:    msg,
	}
}

// Wrap attaches an existing error to an AppError while preserving context.
// It automatically detects validation errors from Gin/go-playground validator.
func Wrap(err error, appErr *AppError) *AppError {
	if err == nil {
		return appErr
	}

	var validationErr validator.ValidationErrors
	if errors.As(err, &validationErr) {
		missingFields := extractMissingFields(validationErr)

		if len(missingFields) > 0 {
			appRes := &AppError{
				Code:       ErrMissingRequiredField.Code,
				HTTPStatus: ErrMissingRequiredField.HTTPStatus,
				Message:    ErrMissingRequiredField.Message,
				Err:        err,
			}
			return appRes.WithData(map[string]interface{}{
				"fields": missingFields,
			})
		}

		return &AppError{
			Code:       ErrInvalidArgument.Code,
			HTTPStatus: ErrInvalidArgument.HTTPStatus,
			Message:    ErrInvalidArgument.Message,
			Err:        err,
		}
	}

	return &AppError{
		Code:       appErr.Code,
		HTTPStatus: appErr.HTTPStatus,
		Message:    appErr.Message,
		Err:        err,
	}
}

// WithData attaches extra contextual data to an AppErrorResponse.
func (e *AppError) WithData(data map[string]interface{}) *AppError {
	appErr := &AppError{
		Code:       e.Code,
		HTTPStatus: e.HTTPStatus,
		Message:    e.Message,
		Err:        e.Err,
	}

	return appErr.attachData(data)
}

func (e *AppError) attachData(data map[string]interface{}) *AppError {
	newErr := *e
	newErrData := map[string]interface{}{}
	for k, v := range data {
		newErrData[k] = v
	}
	return &newErr
}

// Response formats the AppError into a standardized AppErrorResponse struct.
func (e *AppError) Response() *AppErrorResponse {
	resp := &AppErrorResponse{
		Code:      e.HTTPStatus,
		ErrorCode: e.Code,
		Message:   e.Message,
		Data:      map[string]interface{}{},
	}

	// If we have validation errors, extract JSON tag field names
	var validationErr validator.ValidationErrors
	if errors.As(e.Err, &validationErr) {
		missingFields := extractMissingFields(validationErr)
		if len(missingFields) > 0 {
			resp.Data["fields"] = missingFields
		}
	}

	// Include debug info only in development
	if os.Getenv("APP_ENV") == "development" && e.Err != nil {
		resp.Debug = e.Err.Error()
	}

	return resp
}

// extractMissingFields returns snake_case names for missing required fields.
// Example: "Name" -> "name", "ParentID" -> "parent_id"
func extractMissingFields(verrs validator.ValidationErrors) []string {
	missing := make([]string, 0, len(verrs))
	for _, fe := range verrs {
		if fe.Tag() != "required" {
			continue
		}
		field := toSnakeCase(fe.StructField())
		missing = append(missing, field)
	}
	return missing
}

// toSnakeCase converts struct field name to snake_case.
func toSnakeCase(str string) string {
	var result []rune
	for i, r := range str {
		if unicode.IsUpper(r) {
			// Add underscore before uppercase (except first)
			if i > 0 {
				result = append(result, '_')
			}
			result = append(result, unicode.ToLower(r))
		} else {
			result = append(result, r)
		}
	}
	return string(result)
}

// HandleAppError converts any AppError into a proper HTTP JSON response.
// Falls back to 500 if the error type is unknown.
func HandleAppError(c *gin.Context, err error) {
	var appErr *AppError

	_ = c.Error(err)

	if errors.As(err, &appErr) {
		c.JSON(appErr.HTTPStatus, appErr.Response())
		return
	}

	// Fallback to generic 500 error
	fallback := &AppErrorResponse{
		Code:      http.StatusInternalServerError,
		ErrorCode: ErrInternal.Code,
		Message:   ErrInternal.Message,
		Data:      map[string]interface{}{},
	}

	if os.Getenv("APP_ENV") == "development" {
		fallback.Debug = fmt.Sprintf("%v", err)
	}

	c.JSON(http.StatusInternalServerError, fallback)
}
