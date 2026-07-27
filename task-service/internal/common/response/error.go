package response


type ErrorResponse struct {

	Success bool `json:"success"`

	Status int `json:"status"`

	Message string `json:"message"`

}


func Error(
	status int,
	message string,
) ErrorResponse {

	return ErrorResponse{
		Success:false,
		Status:status,
		Message:message,
	}
}