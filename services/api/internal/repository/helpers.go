package repository

import (
	"github.com/noventra/gearhound/services/api/internal/repository/postgres"
	"github.com/noventra/gearhound/services/api/pkg/apperrors"
)

func requireDB(db *postgres.DB) error {
	if db == nil || db.Pool == nil {
		return apperrors.Internal("database not available", apperrors.ErrInternal)
	}
	return nil
}
