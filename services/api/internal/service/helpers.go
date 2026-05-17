package service

import (
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
)

func isNotFound(err error) bool {
	if ae, ok := err.(*apperrors.AppError); ok {
		return ae.Code == "NOT_FOUND"
	}
	return false
}
