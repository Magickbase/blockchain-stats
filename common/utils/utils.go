package utils

import (
	"database/sql"
	"github.com/go-kratos/kratos/v2/errors"
)

func IsKnownServerError(err *errors.Error) bool {
	return false
}

func ConvertNullStringToString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

func ConvertNullInt64ToInt64(ni sql.NullInt64) int64 {
	if ni.Valid {
		return ni.Int64
	}
	return 0
}
