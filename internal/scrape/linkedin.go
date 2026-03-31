package scrape

import (
	"fmt"
	"strings"

	"job-search/internal/format"
	"job-search/internal/models"
	"job-search/internal/search"

	"github.com/gocolly/colly"
	"gorm.io/gorm"
)

func ScrapeLinkedIn(db *gorm.DB) error {
	SetStatus("Fetching from LinkedIn...")

	c := createCollector()

	links := []string{}

	c.OnHTML("ul.jobs-search__results-list > li", func(e *colly.HTMLElement) {
		link := e.ChildAttr("a.base-card__full-link", "href")
		if link != "" {
			links = append(links, link)
		}
	})

	url := "https://www.linkedin.com/jobs/search/?f_WT=2&geoId=92000000&keywords=software%20engineer&location=Worldwide&sortBy=DD"
	err := c.Visit(url)
	if err != nil {
		return err
	}

	numJobs := 0
	if len(links) > 25 {
		numJobs = 25
	} else {
		numJobs = len(links)
	}
	if numJobs == 0 {
		SetSubProgress(1)
		return nil
	}

	for i, link := range links[:numJobs] {
		detailC := c.Clone()

		var title, company, location, description string

		detailC.OnHTML("h1.top-card-layout__title", func(e *colly.HTMLElement) {
			title = strings.TrimSpace(e.Text)
		})

		detailC.OnHTML("a.topcard__org-name-link, span.topcard__org-name", func(e *colly.HTMLElement) {
			company = strings.TrimSpace(e.Text)
		})

		detailC.OnHTML("div.topcard__flavor-row span.topcard__flavor--bullet", func(e *colly.HTMLElement) {
			location = strings.TrimSpace(e.Text)
		})

		detailC.OnHTML("div.show-more-less-html__markup", func(e *colly.HTMLElement) {
			description = format.HTMLToText(e.Text)
		})

		err := detailC.Visit(link)
		if err != nil {
			continue
		}

		if title == "" || link == "" {
			continue
		}

		experience := search.DetermineExperienceRank(title, description, "")

		job := models.Job{
			Title:       title,
			Location:    location,
			Experience:  experience,
			Description: fmt.Sprintf("Company: %s\n\n%s", company, description),
			Link:        link,
			Source:      "LinkedIn",
			Company:     company,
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
