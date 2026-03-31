package search

import (
	"job-search/internal/models"

	"gorm.io/gorm"
)

func NormalizeExistingExperiences(db *gorm.DB) {
	var jobs []models.Job
	db.Find(&jobs)
	for _, j := range jobs {
		standard := DetermineExperienceRank(j.Title, j.Description, j.Source+" "+j.Location+" "+j.Company)
		if j.Experience != standard {
			db.Model(&j).Update("experience", standard)
		}
	}
}
