package main

type APIError struct {
	StatusCode int `json:"status_code"`
	Msg        any
}

type InternalError struct {
	Msg string
}

// has an optional internal error type
type Fault struct {
	APIError
	*InternalError
}

// Implements the Error interface
func (e Fault) Error() string {
	return e.InternalError.Msg
}

func NewFault(statuscode int, public, private error) Fault {
	return Fault{
		APIError: APIError{
			StatusCode: statuscode,
			Msg:        public.Error(),
		},
		InternalError: &InternalError{
			Msg: private.Error(),
		},
	}
}
