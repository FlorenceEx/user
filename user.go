package user

type User struct {
	name  string
	login string
	email string
	age   int
}

func New(name, login string) *User { return &User{name: name, login: login} }

// getters (value receivers)
func (u User) Name() string  { return u.name }
func (u User) Login() string { return u.login }
func (u User) Email() string { return u.email }
func (u User) Age() int      { return u.age }

// setters (pointer receivers)
func (u *User) UpdateName(name string)   { u.name = name }
func (u *User) UpdateLogin(login string) { u.login = login }
func (u *User) SetEmail(email string)    { u.email = email }
func (u *User) SetAge(age int)           { u.age = age }
