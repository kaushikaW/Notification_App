package task

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

// ErrTaskNotFound is returned when a task does not exist or has been soft-deleted.
var ErrTaskNotFound = errors.New("task not found")

type TaskRepository struct {
	db *bun.DB
}

func NewTaskRepository(db *bun.DB) *TaskRepository {
	return &TaskRepository{
		db: db,
	}
}

func (r *TaskRepository) Create(ctx context.Context, task *Task) error {
	_, err := r.db.NewInsert().
		Model(task).
		Exec(ctx)

	return err
}

func (r *TaskRepository) FindByID(ctx context.Context, id uuid.UUID) (*Task, error) {

	task := new(Task)

	err := r.db.NewSelect().
		Model(task).
		Where("id = ?", id).
		Where("is_deleted = ?", false).
		Scan(ctx)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTaskNotFound
	}

	if err != nil {
		return nil, err
	}

	return task, nil
}

func (r *TaskRepository) FindAll(ctx context.Context) ([]Task, error) {

	var tasks []Task

	err := r.db.NewSelect().
		Model(&tasks).
		Where("is_deleted = ?", false).
		Order("id ASC").
		Scan(ctx)

	return tasks, err
}

func (r *TaskRepository) Update(ctx context.Context, task *Task) error {

	res, err := r.db.NewUpdate().
		Model(task).
		WherePK().
		Where("is_deleted = ?", false).
		Exec(ctx)

	if err != nil {
		return err
	}

	return checkRowsAffected(res)
}

func (r *TaskRepository) Delete(ctx context.Context, id uuid.UUID) error {

	res, err := r.db.NewUpdate().
		Model((*Task)(nil)).
		Set("is_deleted = ?", true).
		Where("id = ?", id).
		Where("is_deleted = ?", false).
		Exec(ctx)

	if err != nil {
		return err
	}

	return checkRowsAffected(res)
}

func checkRowsAffected(res sql.Result) error {
	rows, err := res.RowsAffected()

	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrTaskNotFound
	}

	return nil
}
