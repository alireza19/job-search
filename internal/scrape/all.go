package scrape

import (
	"time"

	"gorm.io/gorm"
)

func ScrapeAll(db *gorm.DB) error {
	SetProgress(0, 3, "Starting job scraping...")

	SetProgress(0, 3, "Fetching from RemoteOK...")
	SetSubProgress(0)
	if err := ScrapeRemoteOK(db); err != nil {
		SetStatus("RemoteOK failed, continuing...")
	} else {
		SetProgress(1, 3, "RemoteOK completed successfully")
	}

	time.Sleep(3 * time.Second)

	SetProgress(1, 3, "Fetching from Remotive API...")
	SetSubProgress(0)
	if err := ScrapeRemotive(db); err != nil {
		SetStatus("Remotive failed, continuing...")
	} else {
		SetProgress(2, 3, "Remotive completed successfully")
	}

	time.Sleep(3 * time.Second)

	SetProgress(2, 3, "Fetching from LinkedIn...")
	SetSubProgress(0)
	if err := ScrapeLinkedIn(db); err != nil {
		SetStatus("LinkedIn failed, continuing...")
	} else {
		SetProgress(3, 3, "LinkedIn completed successfully")
	}

	SetProgress(3, 3, "All scraping completed! Preparing search interface...")
	MarkComplete()
	return nil
}
