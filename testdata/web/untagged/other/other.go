// Package other declares forms that another package reads.
package other

// SignUp has a tag that the framework doesn't read.
type SignUp struct {
	Email string `json:"email" validate:"required,email"`
	Role  string `form:"user_role"`
}

// Plain is a struct without a name.
type Plain = struct {
	Email string `json:"email" validate:"required,email"`
}
