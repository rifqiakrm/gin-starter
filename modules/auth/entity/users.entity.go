package entity

import (
	"database/sql"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"gin-starter/common/sqlconv"
	commonEntity "gin-starter/entity"
)

const (
	usersTableName = "auth.users"
)

// User represents the auth user entity.
type User struct {
	ID                  uuid.UUID      `json:"id"`
	OrgUnitID           uuid.UUID      `json:"org_unit_id"`
	EmployeeID          string         `json:"employee_id"`
	Name                string         `json:"name"`
	Title               sql.NullString `json:"title"`
	Email               string         `json:"email"`
	Username            sql.NullString `json:"username"`
	Password            string         `json:"password"`
	PhoneNumber         sql.NullString `json:"phone_number"`
	Address             sql.NullString `json:"address"`
	DOB                 sql.NullTime   `json:"dob"`
	Photo               sql.NullString `json:"photo"`
	ForgotPasswordToken sql.NullString `json:"forgot_password_token"`
	OTP                 sql.NullString `json:"otp"`
	Status              string         `json:"status"`
	commonEntity.Auditable
}

// TableName returns the database table name for User.
func (m *User) TableName() string {
	return usersTableName
}

// NewUser creates a new User instance with hashed password and auditable info.
func NewUser(
	orgUnitID uuid.UUID,
	employeeID string,
	name string,
	email string,
	password string,
	address string,
	dob string,
	photo string,
	phoneNumber string,
	createdBy uuid.UUID,
) *User {
	// Generate hashed password
	passwordHash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	return &User{
		ID:          uuid.New(),
		OrgUnitID:   orgUnitID,
		EmployeeID:  employeeID,
		Name:        name,
		Email:       email,
		Password:    string(passwordHash),
		Address:     sqlconv.StringToNullString(address),
		PhoneNumber: sqlconv.StringToNullString(phoneNumber),
		Photo:       sqlconv.StringToNullString(photo),
		DOB:         sqlconv.StringToNullTime(dob),
		OTP:         sql.NullString{},
		Status:      "ACTIVATED",
		Auditable:   commonEntity.NewAuditable(createdBy),
	}
}
