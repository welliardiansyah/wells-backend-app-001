package entities

import (
	"github.com/google/uuid"
)

func ParseUUID(id string) uuid.UUID {
	parsedUUID, err := uuid.Parse(id)
	if err != nil {
		return uuid.Nil
	}
	return parsedUUID
}
