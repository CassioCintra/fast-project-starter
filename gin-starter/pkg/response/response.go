package response

type Body struct {
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
	Message string `json:"message,omitempty"`
}

func OK(data any) Body {
	return Body{Data: data}
}

func Err(message string) Body {
	return Body{Error: message}
}
