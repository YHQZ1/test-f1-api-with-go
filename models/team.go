package models

type Team struct {
	Name string `json:"name"`
	Drivers []string `json:"drivers"`
}