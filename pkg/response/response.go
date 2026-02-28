package response

type Response struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	IsSuccess bool        `json:"isSuccess"`
	Data      interface{} `json:"data"`
}

// Success returns a successful response
func Success(code int, message string, data interface{}) Response {
	return Response{
		Code:      code,
		Message:   message,
		IsSuccess: true,
		Data:      data,
	}
}

// Error returns an error response
func Error(code int, message string) Response {
	return Response{
		Code:      code,
		Message:   message,
		IsSuccess: false,
		Data:      nil,
	}
}
