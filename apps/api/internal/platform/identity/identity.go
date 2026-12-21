package identity

import (
	"context"
	"github.com/google/uuid"
)

type Role string

const (
	Patient    Role = "patient"
	Doctor     Role = "doctor"
	Nurse      Role = "nurse"
	Pharmacist Role = "pharmacist"
	Lab        Role = "lab"
	Insurance  Role = "insurance"
	Admin      Role = "admin"
)

type Identity struct {
	UserID       uuid.UUID
	Role         Role
	BranchIDs    []uuid.UUID
	ActiveBranch uuid.UUID
	PatientID    uuid.UUID
}

type contextKey struct{}

func With(ctx context.Context, value Identity) context.Context {
	return context.WithValue(ctx, contextKey{}, value)
}
func From(ctx context.Context) (Identity, bool) {
	value, ok := ctx.Value(contextKey{}).(Identity)
	return value, ok
}
