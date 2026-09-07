package persistence

import "github.com/google/uuid"

func GenerateId() uuid.UUID {
	id, _ := uuid.NewV7()
	return id
}
