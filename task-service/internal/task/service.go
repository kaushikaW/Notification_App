package task


import (
	"context"
	"errors"

	"journal_app/internal/user"

	"github.com/google/uuid"
)



type TaskService struct {


	repository *TaskRepository


	userClient *user.Client

}



func NewTaskService(
	repository *TaskRepository,
	userClient *user.Client,
)*TaskService{


	return &TaskService{

		repository: repository,

		userClient:userClient,
	}

}

func (s *TaskService) CreateTask(
	ctx context.Context,
	task *Task,
) error {



	if task.Title == "" {

		return errors.New(
			"task title is required",
		)
	}



	if task.AssignedTo != 0 {


		_,err:=s.userClient.GetUser(
			ctx,
			task.AssignedTo,
		)


		if err != nil {

			return errors.New(
				"assigned user does not exist",
			)
		}

	}



	task.ID=uuid.New()


	if task.Status==""{

		task.Status="TODO"

	}



	task.IsDeleted=false



	return s.repository.Create(
		ctx,
		task,
	)
}

func (s *TaskService) BuildTaskResponse(
	ctx context.Context,
	task *Task,
) (TaskResponse,error){


	var createdBy UserResponse


	creator,err:=s.userClient.GetUser(
		ctx,
		task.CreatedBy,
	)


	if err != nil {
		return TaskResponse{},err
	}


	createdBy.ID = creator.ID
	createdBy.Username = creator.Username



	var assignedTo *UserResponse


	if task.AssignedTo != 0 {


		user,err:=s.userClient.GetUser(
			ctx,
			task.AssignedTo,
		)


		if err != nil {

			return TaskResponse{},err
		}



		assignedTo=&UserResponse{

			ID:user.ID,

			Username:user.Username,
		}
	}



	return TaskResponse{

		ID:task.ID.String(),

		Title:task.Title,

		Description:task.Description,

		Status:task.Status,

		CreatedBy:createdBy,

		AssignedTo:assignedTo,
	},nil

}

func (s *TaskService) GetTaskByID(ctx context.Context, id uuid.UUID) (*Task, error) {

	task, err := s.repository.FindByID(ctx, id)

	if err != nil {
		return nil, err
	}

	return task, nil
}

func (s *TaskService) GetTasks(ctx context.Context) ([]Task, error) {

	return s.repository.FindAll(ctx)
}

// UpdateTask applies changes on top of the existing stored task rather than
// blindly overwriting the row, so fields omitted from the incoming request
// (e.g. created_by, is_deleted) are never wiped out.
func (s *TaskService) UpdateTask(ctx context.Context, id uuid.UUID, input *Task) (*Task, error) {

	if input.Title == "" {
		return nil, errors.New("task title is required")
	}

	existing, err := s.repository.FindByID(ctx, id)

	if err != nil {
		return nil, err
	}

	existing.Title = input.Title
	existing.Description = input.Description
	existing.AssignedTo = input.AssignedTo

	if input.Status != "" {
		existing.Status = input.Status
	}

	if err := s.repository.Update(ctx, existing); err != nil {
		return nil, err
	}

	return existing, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, id uuid.UUID) error {

	return s.repository.Delete(ctx, id)
}
