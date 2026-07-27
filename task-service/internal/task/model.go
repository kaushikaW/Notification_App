package task

import (
	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type Task struct {
	bun.BaseModel `bun:"table:tasks"`

	ID uuid.UUID `bun:"id,type:uuid,pk" json:"id"`

	Title       string `bun:"title,notnull" json:"title"`
	Description string `bun:"description,nullzero" json:"description,omitempty"`

	CreatedBy  int64 `bun:"created_by,notnull" json:"created_by"`
	AssignedTo int64 `bun:"assigned_to,nullzero" json:"assigned_to,omitempty"`

	Status string `bun:"status,notnull" json:"status,omitempty"`

	IsDeleted bool `bun:"is_deleted,notnull,default:false" json:"-"`
}
