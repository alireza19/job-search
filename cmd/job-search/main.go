package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	dbpkg "job-search/internal/db"
	"job-search/internal/scrape"
	"job-search/internal/search"
	"job-search/internal/tui"
)

func main() {
	db, err := dbpkg.Open("jobs.db")
	if err != nil {
		panic("failed to connect database")
	}
	if err := dbpkg.AutoMigrate(db); err != nil {
		panic(err)
	}

	search.NormalizeExistingExperiences(db)
	scrape.Reset()

	model := tui.New(db)

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}
