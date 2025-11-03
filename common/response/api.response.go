// Package response provides standardized API responses.
package response

// APIResponseList defines a generic interface for API responses.
// It provides methods to retrieve response code, message, and data.
type APIResponseList interface {
	GetCode() int
	GetMessage() string
	GetData() interface{}
}

// apiResponseList is the concrete implementation of APIResponseList.
// It encapsulates the HTTP status code, response message, and optional data payload.
type apiResponseList struct {
	Code      int         `json:"code"`
	ErrorCode string      `json:"error_code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data"`
	Debug     string      `json:"debug,omitempty"`
}

// GetCode returns the HTTP status code of the response.
func (a apiResponseList) GetCode() int {
	return a.Code
}

// GetMessage returns the response message.
func (a apiResponseList) GetMessage() string {
	return a.Message
}

// GetData returns the response data payload.
func (a apiResponseList) GetData() interface{} {
	return a.Data
}

// SuccessAPIResponse creates a standardized success response.
// Parameters:
//   - code: HTTP status code (e.g., 200).
//   - message: A success message.
//   - data: Optional data payload to include in the response.
//
// Returns an APIResponseList that can be serialized into JSON.
func SuccessAPIResponse(code int, message string, data interface{}) APIResponseList {
	if data == nil {
		data = map[string]interface{}{}
	}

	return &apiResponseList{
		Code:    code,
		Message: message,
		Data:    data,
	}
}
