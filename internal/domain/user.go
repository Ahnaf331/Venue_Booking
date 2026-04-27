package domain

import "time"

// Role controls what actions a user may perform.
type Role string

const (
	RoleAdmin    Role = "admin"
	RoleCustomer Role = "customer"
)

// User is a core domain entity.
// All fields are unexported — callers must go through the constructor and
// getter methods. This is Encapsulation: internal state is hidden and can
// only be changed through controlled methods.
type User struct {
	id        string
	name      string
	email     string
	phone     string
	role      Role
	createdAt time.Time
}

// NewUser is the constructor (Factory Method within the domain layer).
// It guarantees a User is always in a valid state.
func NewUser(id, name, email, phone string, role Role) *User {
	return &User{
		id:        id,
		name:      name,
		email:     email,
		phone:     phone,
		role:      role,
		createdAt: time.Now(),
	}
}

func (u *User) ID() string        { return u.id }
func (u *User) Name() string      { return u.name }
func (u *User) Email() string     { return u.email }
func (u *User) Phone() string     { return u.phone }
func (u *User) Role() Role        { return u.role }
func (u *User) CreatedAt() time.Time { return u.createdAt }
func (u *User) IsAdmin() bool     { return u.role == RoleAdmin }
