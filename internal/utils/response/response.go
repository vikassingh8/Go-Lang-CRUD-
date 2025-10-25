package response

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

const (
	StatusSuccess = "success"
	StatusError   = "error"
)
type ErrorResponse struct{
	Status string `json:"status"`
	Error string `json:"error"`
}

func WriteResponse(w http.ResponseWriter,status int, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(data)
	

}



func WriteErrorResponse(err error)ErrorResponse{
	return ErrorResponse{
		Status: StatusError,
		Error: err.Error(),
	}


}

func ValidationErrorResponse(err validator.ValidationErrors) ErrorResponse {
	var errMsgs []string
	for _,err:=range err {
		switch err.ActualTag() {
		case "required":
			errMsgs = append(errMsgs, err.Field()+" is required")
		case "gte":
			errMsgs = append(errMsgs, fmt.Sprintf("%s must be greater than or equal to %s", err.Field(), err.Param()))
		case "lte":
			errMsgs = append(errMsgs, fmt.Sprintf("%s must be less than or equal to %s", err.Field(), err.Param()))
		default:
			errMsgs = append(errMsgs, fmt.Sprintf("%s is not valid", err.Field()))
		}
	}

	return ErrorResponse{
		Status: StatusError,
		Error: strings.Join(errMsgs, ", "),
	}
}