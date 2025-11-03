package resource

import (
	"gin-starter/common/constant"
	"gin-starter/modules/auth/entity"
)

//
// Request Structs
//

// CreateUserRequest represents the payload required to create a new auth.
// It includes basic auth details and an uploaded profile photo.
type CreateUserRequest struct {
	EmployeeID  string   `form:"employee_id" json:"employee_id" binding:"required"`
	Name        string   `form:"name" json:"name" binding:"required"`
	Email       string   `form:"email" json:"email" binding:"required"`
	Password    string   `form:"password" json:"password" binding:"required"`
	Address     string   `form:"address" json:"address" binding:"required"`
	DOB         string   `form:"dob" json:"dob" binding:"required"`
	PhoneNumber string   `form:"phone_number" json:"phone_number" binding:"required"`
	Photo       string   `form:"photo" json:"photo" binding:"required"`
	Roles       []string `form:"roles" json:"roles"`
	ExtraPerms  []string `form:"extra_perms" json:"extra_perms"`
}

//
// Request Structs
//

// UpdateUserRequest represents the payload for updating an auth's profile.
// Fields are optional, allowing partial updates of auth information.
type UpdateUserRequest struct {
	ID          string `form:"id" json:"id"`
	Name        string `form:"name" json:"name"`
	Email       string `form:"email" json:"email"`
	DOB         string `form:"dob" json:"dob"`
	PhoneNumber string `form:"phone_number" json:"phone_number"`
	Photo       string `form:"photo" json:"photo"`
}

// ChangePasswordRequest represents the payload for changing an auth's password.
// It requires the old password, new password, and confirmation of the new password.
type ChangePasswordRequest struct {
	OldPassword             string `form:"old_password" json:"old_password" binding:"required"`
	NewPassword             string `form:"new_password" json:"new_password" binding:"required"`
	NewPasswordConfirmation string `form:"new_password_confirmation" json:"new_password_confirmation" binding:"required"`
}

// ForgotPasswordRequest represents the payload used to initiate a
// password reset process via the auth's registered email.
type ForgotPasswordRequest struct {
	Email string `form:"email" json:"email" binding:"required"`
}

// ForgotPasswordChangeRequest represents the payload used to update a
// password after initiating the reset process with a valid token.
type ForgotPasswordChangeRequest struct {
	Token                   string `form:"token" json:"token" binding:"required"`
	NewPassword             string `form:"new_password" json:"new_password" binding:"required"`
	NewPasswordConfirmation string `form:"new_password_confirmation" json:"new_password_confirmation" binding:"required"`
}

// GetUserByForgotPasswordTokenRequest represents the request for retrieving
// auth details using a forgot-password token.
type GetUserByForgotPasswordTokenRequest struct {
	Token string `uri:"token" json:"token" binding:"required"`
}

// VerifyOTPRequest represents the payload required to verify an OTP (One-Time Password).
type VerifyOTPRequest struct {
	Code string `form:"code" json:"code" binding:"required"`
}

//
// Response Structs
//

// UserResource represents the response model for an auth's profile information.
// It includes identity, contact details, status, and timestamps.
type UserResource struct {
	ID          string `json:"id"`
	OrgUnitID   string `json:"org_unit_id"`
	EmployeeID  string `json:"employee_id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	OTPIsNull   bool   `json:"otp_is_null"`
	Address     string `json:"address"`
	PhoneNumber string `json:"phone_number"`
	DOB         string `json:"dob"`
	Status      string `json:"status"`
	Photo       string `json:"photo"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

//
// Factory Functions
//

// NewUserResource creates a new User response object from an entity.User.
// It maps fields from the entity model, formats timestamps, and builds
// a fully qualified image path for the auth's photo.
func NewUserResource(user *entity.User) *UserResource {
	otpIsNull := false
	if user.OTP.String != "" {
		otpIsNull = true
	}

	dob := "1970-01-01"
	if user.DOB.Valid {
		dob = user.DOB.Time.Format(constant.DefaultTimeFormat)
	}

	return &UserResource{
		ID:          user.ID.String(),
		OrgUnitID:   user.OrgUnitID.String(),
		EmployeeID:  user.EmployeeID,
		Name:        user.Name,
		Email:       user.Email,
		Address:     user.Address.String,
		PhoneNumber: user.PhoneNumber.String,
		DOB:         dob,
		Photo:       user.Photo.String,
		Status:      user.Status,
		OTPIsNull:   otpIsNull,
		CreatedAt:   user.CreatedAt.Format(constant.DefaultTimeFormat),
		UpdatedAt:   user.UpdatedAt.Format(constant.DefaultTimeFormat),
	}
}
