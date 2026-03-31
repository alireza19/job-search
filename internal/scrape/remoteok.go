package scrape

import (
	"fmt"
	"strings"

	"job-search/internal/models"
	"job-search/internal/search"

	"github.com/gocolly/colly"
	"gorm.io/gorm"
)

func ScrapeRemoteOK(db *gorm.DB) error {
	SetStatus("Fetching from RemoteOK...")
	SetSubProgress(0)
	c := createCollector()

	type jobData struct {
		title    string
		company  string
		location string
		tags     string
		link     string
	}

	var jobs []jobData

	c.OnHTML("tr.job", func(e *colly.HTMLElement) {
		title := strings.TrimSpace(e.ChildText("td.company h2"))
		company := strings.TrimSpace(e.ChildText("td.company h3"))
		location := "Remote"
		tags := strings.TrimSpace(e.ChildText("td.tags"))
		link := "https://remoteok.io" + e.ChildAttr("td.company a", "href")

		if title == "" {
			return
		}

		jobs = append(jobs, jobData{
			title:    title,
			company:  company,
			location: location,
			tags:     tags,
			link:     link,
		})
	})

	err := c.Visit("https://remoteok.io/")
	if err != nil {
		return err
	}

	numJobs := len(jobs)
	if numJobs == 0 {
		SetSubProgress(1)
		return nil
	}

	for i, j := range jobs {
		experience := search.DetermineExperienceRank(j.title, "", j.tags)

		job := models.Job{
			Title:       j.title,
			Location:    j.location,
			Experience:  experience,
			Description: fmt.Sprintf("Company: %s | Tags: %s", j.company, j.tags),
			Link:        j.link,
			Source:      "RemoteOK",
			Company:     j.company,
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
