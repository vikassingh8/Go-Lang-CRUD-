package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/vikassingh8/Go/internal/storage"
	types "github.com/vikassingh8/Go/internal/type"
	"github.com/vikassingh8/Go/internal/utils/response"
)

func New( storage storage.Storage ) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		var student types.Student;
		err:=json.NewDecoder(r.Body).Decode(&student)
		if errors.Is(err, io.EOF){
			response.WriteResponse(w,http.StatusBadRequest,response.WriteErrorResponse(fmt.Errorf("request body is empty")))
			return
		}
		if err!=nil{
			response.WriteResponse(w,http.StatusBadRequest,response.WriteErrorResponse(err))
			return
		}
		if err := validator.New().Struct(student); err != nil {
			response.WriteResponse(w,http.StatusBadRequest,response.ValidationErrorResponse(err.(validator.ValidationErrors)))
			return
		}


		id, err := storage.CreateStudent(student.Name, student.Age)
		slog.Info("student created",slog.Int("id",id))
		if err != nil {
			response.WriteResponse(w,http.StatusInternalServerError,response.WriteErrorResponse(err))
			return
		}

	
		
		response.WriteResponse(w,http.StatusCreated,map[string]int{
			"id": id,
		})
	}
}

func GetByID( storage storage.Storage ) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		// Extract ID from URL
		idStr := r.PathValue("id")

		// convert id string to integer
		id, err := strconv.Atoi(idStr)
		if err != nil {
			response.WriteResponse(w, http.StatusBadRequest, response.WriteErrorResponse(fmt.Errorf("invalid id: %w", err)))
			return
		}

		student, err := storage.GetByID(id)

		if err != nil {
			response.WriteResponse(w,http.StatusInternalServerError,response.WriteErrorResponse(err))
			return
		}
		response.WriteResponse(w,http.StatusOK,student)
	}}
 
