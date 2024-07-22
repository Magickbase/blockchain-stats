package errorx

import "github.com/go-kratos/kratos/v2/errors"

type CodeErrorResponse struct {
	Code     int32             `json:"code,omitempty"`
	Reason   string            `json:"reason,omitempty"`
	Message  string            `json:"message,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

func Data(e *errors.Error) (int, *CodeErrorResponse) {
	return int(e.Code), &CodeErrorResponse{
		Code:     e.Code,
		Reason:   e.Reason,
		Message:  e.Message,
		Metadata: e.Metadata,
	}
}
