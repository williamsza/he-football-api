package domain

import "time"

type Club struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	State        string    `json:"state"`
	CreationDate time.Time `json:"creation_date"`
	IsActive     bool      `json:"is_active"`
}

func (c *Club) Activate() {
	c.IsActive = true
}

func (c *Club) Deactivate() {
	c.IsActive = false
}

func (c *Club) UpdateName(name string) {
	c.Name = name
}

func (c *Club) UpdateState(state string) {
	c.State = state
}