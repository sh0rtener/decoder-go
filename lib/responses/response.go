package responses

type Response struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
	Data       any    `json:"data"`
}

func NewSuccess(data any) Response {
	return Response{
		StatusCode: 200,
		Message:    "success",
		Data:       data,
	}
}

func NewBadRequest(message string) Response {
	return Response{
		StatusCode: 400,
		Message:    "invalid input data",
		Data:       nil,
	}
}

func NewServerError() Response {
	return Response{
		StatusCode: 500,
		Message:    "internal server error",
		Data:       nil,
	}
}
