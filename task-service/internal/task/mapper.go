package task




func ToTaskResponse(
	task *Task,
	createdBy UserResponse,
	assignedTo *UserResponse,
) TaskResponse {


	return TaskResponse{


		ID: task.ID.String(),


		Title: task.Title,


		Description: task.Description,


		Status: task.Status,


		CreatedBy: createdBy,


		AssignedTo: assignedTo,
	}

}