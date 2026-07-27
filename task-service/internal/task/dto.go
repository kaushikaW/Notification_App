package task


type CreateTaskRequest struct {

	Title string `json:"title"`

	Description string `json:"description"`

	AssignedTo int64 `json:"assignedTo"`
}



type UpdateTaskRequest struct {

	Title string `json:"title"`

	Description string `json:"description"`

	Status string `json:"status"`

	AssignedTo int64 `json:"assignedTo"`
}





type UserResponse struct {

	ID int64 `json:"id"`

	Username string `json:"username"`
}



type TaskResponse struct {


	ID string `json:"id"`


	Title string `json:"title"`


	Description string `json:"description"`


	Status string `json:"status"`


	CreatedBy UserResponse `json:"createdBy"`


	AssignedTo *UserResponse `json:"assignedTo"`
}