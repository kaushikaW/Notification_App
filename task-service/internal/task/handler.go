package task

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"journal_app/internal/auth"
	"journal_app/internal/common/response"
)


type TaskHandler struct {
	service *TaskService
}


func NewTaskHandler(
	service *TaskService,
) *TaskHandler {

	return &TaskHandler{
		service: service,
	}
}



func writeJSON(
	w http.ResponseWriter,
	status int,
	data any,
) {

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(status)

	json.NewEncoder(w).Encode(data)
}



// POST /tasks

func (h *TaskHandler) CreateTask(
	w http.ResponseWriter,
	r *http.Request,
) {


	claims,ok := auth.GetClaims(
		r.Context(),
	)


	if !ok {

		writeJSON(
			w,
			http.StatusUnauthorized,
			response.Error(
				401,
				"user authentication required",
			),
		)

		return
	}



	var request CreateTaskRequest


	err := json.NewDecoder(
		r.Body,
	).Decode(&request)



	if err != nil {

		writeJSON(
			w,
			400,
			response.Error(
				400,
				"invalid request body",
			),
		)

		return
	}



	task := Task{

		Title: request.Title,

		Description: request.Description,

		AssignedTo: request.AssignedTo,

		CreatedBy: claims.UserID,
	}



	err = h.service.CreateTask(
		r.Context(),
		&task,
	)



	if err != nil {

		writeJSON(
			w,
			400,
			response.Error(
				400,
				err.Error(),
			),
		)

		return
	}



	taskResponse,err := h.service.BuildTaskResponse(
		r.Context(),
		&task,
	)



	if err != nil {

		writeJSON(
			w,
			500,
			response.Error(
				500,
				err.Error(),
			),
		)

		return
	}



	writeJSON(
		w,
		201,
		response.Success(
			201,
			"task created successfully",
			taskResponse,
		),
	)

}






// GET /tasks/{id}

func (h *TaskHandler) GetTask(
	w http.ResponseWriter,
	r *http.Request,
){


	id,err:=uuid.Parse(
		chi.URLParam(r,"id"),
	)



	if err != nil {

		writeJSON(
			w,
			400,
			response.Error(
				400,
				"invalid task id",
			),
		)

		return
	}



	task,err:=h.service.GetTaskByID(
		r.Context(),
		id,
	)



	if err != nil {


		if errors.Is(err,ErrTaskNotFound){

			writeJSON(
				w,
				404,
				response.Error(
					404,
					"task not found",
				),
			)

			return
		}



		writeJSON(
			w,
			500,
			response.Error(
				500,
				err.Error(),
			),
		)

		return
	}



	taskResponse,err:=h.service.BuildTaskResponse(
		r.Context(),
		task,
	)



	if err != nil {

		writeJSON(
			w,
			500,
			response.Error(
				500,
				err.Error(),
			),
		)

		return
	}



	writeJSON(
		w,
		200,
		response.Success(
			200,
			"task retrieved successfully",
			taskResponse,
		),
	)

}





// GET /tasks

func (h *TaskHandler) GetTasks(
	w http.ResponseWriter,
	r *http.Request,
){


	tasks,err:=h.service.GetTasks(
		r.Context(),
	)



	if err != nil {

		writeJSON(
			w,
			500,
			response.Error(
				500,
				err.Error(),
			),
		)

		return
	}



	result:=make(
		[]TaskResponse,
		0,
	)



	for _,task:=range tasks{


		item,err:=h.service.BuildTaskResponse(
			r.Context(),
			&task,
		)


		if err != nil {

			continue
		}


		result=append(
			result,
			item,
		)
	}



	writeJSON(
		w,
		200,
		response.Success(
			200,
			"tasks retrieved successfully",
			result,
		),
	)

}