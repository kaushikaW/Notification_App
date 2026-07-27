package response


type ApiResponse[T any] struct {

	Success bool `json:"success"`

	Status int `json:"status"`

	Message string `json:"message"`

	Data T `json:"data"`
}



type MessageResponse struct {

	Message string `json:"message"`
}



func Success[T any](
	status int,
	message string,
	data T,
) ApiResponse[T] {


	return ApiResponse[T]{

		Success:true,

		Status:status,

		Message:message,

		Data:data,
	}
}



func Message(
	status int,
	message string,
) ApiResponse[MessageResponse] {


	return ApiResponse[MessageResponse]{

		Success:true,

		Status:status,

		Message:message,

		Data:MessageResponse{
			Message:message,
		},
	}
}