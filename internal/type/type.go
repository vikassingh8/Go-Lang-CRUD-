package types

// Type is a sample struct for demonstration purposes.
type Student struct{
	ID   int
	Name string 	`validate:"required"`
	Age  int 	`validate:"required"`
}