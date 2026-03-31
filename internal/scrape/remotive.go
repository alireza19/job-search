package scrape

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"job-search/internal/format"
	"job-search/internal/models"
	"job-search/internal/search"

	"gorm.io/gorm"
)

type remotiveResponse struct {
	Jobs []struct {
		Title                     string `json:"title"`
		CompanyName               string `json:"company_name"`
		CandidateRequiredLocation string `json:"candidate_required_location"`
		Description               string `json:"description"`
		URL                       string `json:"url"`
		Category                  string `json:"category"`
	} `json:"jobs"`
}

func ScrapeRemotive(db *gorm.DB) error {
	client := &http.Client{Timeout: 20 * time.Second}
	endpoint := "https://remotive.com/api/remote-jobs"
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", getRandomUserAgent())

	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return fmt.Errorf("remotive: status %d: %s", res.StatusCode, string(body))
	}
	var payload remotiveResponse
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return err
	}

	numJobs := len(payload.Jobs)
	if numJobs == 0 {
		SetSubProgress(1)
		return nil
	}

	for i, j := range payload.Jobs {
		clean := format.HTMLToText(j.Description)
		experience := search.DetermineExperienceRank(j.Title, clean, j.Category)

		job := models.Job{
			Title:       j.Title,
			Location:    j.CandidateRequiredLocation,
			Experience:  experience,
			Description: fmt.Sprintf("Company: %s\nCategory: %s\n\n%s", j.CompanyName, j.Category, clean),
			Link:        j.URL,
			Source:      "Remotive",
			Company:     j.CompanyName,
		}

		var existing models.Job
		if err := db.Where("link = ?", job.Link).First(&existing).Error; err == gorm.ErrRecordNotFound {
			db.Create(&job)
			AddFeed(fmt.Sprintf("Added: %s (%s)", job.Title, job.Company))
		}

		SetSubProgress(float64(i+1) / float64(numJobs))
	}
	return nil
}
