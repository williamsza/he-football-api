package domain

import "time"

type Stadium struct {
	ID   string    `json:"id"`
	Name string    `json:"name"`
}

func NewStadium(id, name string) *Stadium {
	return &Stadium{
		ID:   id,
		Name: name,
	}
}

func (s *Stadium) UpdateName(name string) {
	s.Name = name
}