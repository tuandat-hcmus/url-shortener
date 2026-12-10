package response

import (
	"errors"
	"github.com/go-playground/validator/v10"
)

// Message represents a structured response message
type Message struct {
	Message string `json:"message"`
	Details any   `json:"details,omitempty"`
}

var (
	InternalErrResponse = Message{
		Message: "Internal Server Error",
		Details: nil,
	}
	InputErrResponse = Message{
		Message: "Invalid Input",
		Details: nil,
	}
)

// InputFieldError processes validation errors and returns a structured message
func InputFieldError(err error) Message {
   if ok := errors.As(err, &validator.ValidationErrors{}); !ok {
      return InputErrResponse
   }
   var errs []string
   for _, err := range err.(validator.ValidationErrors) {
      errs = append(errs, err.Field()+" is invalid ("+err.Tag()+")")
   }
   return Message{
      Message: "Invalid input",
      Details: errs,
   }
}
