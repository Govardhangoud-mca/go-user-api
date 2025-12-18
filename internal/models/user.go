package models

type CreateUserRequest struct {
	Name string `json:"name"`
	Dob  string `json:"dob"` // Format: YYYY-MM-DD
}
