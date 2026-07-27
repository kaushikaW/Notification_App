package user


type UserResponse struct {

	ID int64 `json:"id"`

	Username string `json:"username"`
}



type APIResponse struct {

	Success bool `json:"success"`

	Status int `json:"status"`

	Message string `json:"message"`

	Data UserResponse `json:"data"`
}