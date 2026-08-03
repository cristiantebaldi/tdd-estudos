package domain

import "errors"

type User struct {
	id   string
	name string
}

func NewUser(id, name string) (*User, error) {
	if id == "" {
		return nil, errors.New("O ID é obrigatório")
	}
	if name == "" {
		return nil, errors.New("O nome é obrigatório")
	}
	return &User{id: id, name: name}, nil
}

func RestoreUser(id, name string) *User {
	return &User{id: id, name: name}
}

func (u *User) ID() string {
	return u.id
}

func (u *User) Name() string {
	return u.name
}
