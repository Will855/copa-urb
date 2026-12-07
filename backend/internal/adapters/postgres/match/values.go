package match

import (
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// nullableUUID convierte un id de texto en un UUID o NULL.
func nullableUUID(value string) (any, error) {
	if value == "" {
		return nil, nil
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return nil, err
	}
	return id, nil
}

// nullableTime convierte un instante opcional en un valor o NULL.
func nullableTime(value *time.Time) (any, error) {
	if value == nil {
		return nil, nil
	}
	t := value.UTC()
	return t, nil
}

// nullableText convierte un texto vacio en NULL.
func nullableText(value string) any {
	if value == "" {
		return nil
	}
	return value
}

// int8Value extrae el valor de un bigint nullable.
func int8Value(v pgtype.Int8) int64 {
	if !v.Valid {
		return 0
	}
	return v.Int64
}
