package models

import "gorm.io/gorm"

type Job struct {
	gorm.Model
	Title       string
	Location    string
	Experience  string
	Description string
	Link        string
	Source      string
	Company     string
}
