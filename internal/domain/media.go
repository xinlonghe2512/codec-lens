package domain

type Media struct {
	Base

	Title    string `json:"title" db:"title"`
	Duration int    `json:"duration" db:"duration"`
}
