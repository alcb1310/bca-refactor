package utils

type APIError struct {
	Code int            `json:"code"`
	Msg  string         `json:"msg"`
	Info map[string]any `json:"info"`
}

func (e APIError) Error() string {
	return e.Msg
}
