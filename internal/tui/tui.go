package tui

import (
	"fmt"
	"strings"
	"time"

	"job-search/internal/format"
	"job-search/internal/models"
	"job-search/internal/scrape"
	"job-search/internal/search"

	"unicode"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"gorm.io/gorm"
)

var (
	subtle    = lipgloss.AdaptiveColor{Light: "#C0C0C0", Dark: "#808080"} // Silver/Gray
	highlight = lipgloss.AdaptiveColor{Light: "#FF8C00", Dark: "#FFA500"} // Orange
	selected  = lipgloss.AdaptiveColor{Light: "#0080FF", Dark: "#4A9EFF"} // Blue

	titleStyle = lipgloss.NewStyle().
			MarginLeft(2).
			Foreground(highlight).
			Bold(true)

	searchStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(highlight).
			Padding(1, 2).
			Width(50)

	listStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(subtle).
			Padding(1, 2).
			Width(50)

	detailsStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(subtle).
			Padding(1, 2).
			Width(80)

	selectedItemStyle = lipgloss.NewStyle().
				Foreground(selected).
				Bold(true)

	helpStyle = lipgloss.NewStyle().
			Foreground(subtle).
			Italic(true)
)

type Model struct {
	db               *gorm.DB
	textInput        textinput.Model
	jobList          list.Model
	selectedJob      *models.Job
	viewport         viewport.Model
	state            string
	err              error
	width            int
	height           int
	scrapingComplete bool
	scrapingStatus   string
	history          []string
	historyIdx       int
	focusedPane      string // "list" or "details"
	progress         progress.Model
	feed             []string
	progressCurrent  int
	progressTotal    int
	subProgress      float64
}

type jobItem struct {
	job models.Job
}

func (i jobItem) Title() string       { return i.job.Title }
func (i jobItem) Description() string { return i.job.Location }
func (i jobItem) FilterValue() string { return i.job.Title }

type scrapingCompleteMsg struct{}
type scrapingStatusMsg struct {
	isComplete  bool
	message     string
	current     int
	total       int
	feed        []string
	subProgress float64
}

func checkScrapingStatus() tea.Cmd {
	return func() tea.Msg {
		done, msg, cur, tot, f, sub := scrape.GetStatus()
		if done {
			return scrapingCompleteMsg{}
		}
		return scrapingStatusMsg{
			isComplete:  false,
			message:     msg,
			current:     cur,
			total:       tot,
			feed:        f,
			subProgress: sub,
		}
	}
}

func New(db *gorm.DB) Model {
	ti := textinput.New()
	ti.Placeholder = "Enter search query..."
	ti.Focus()
	ti.CharLimit = 156

	return Model{
		db:               db,
		textInput:        ti,
		state:            "search",
		scrapingComplete: false,
		scrapingStatus:   "Ready. Type /fetch to fetch jobs.",
		history:          []string{},
		historyIdx:       -1,
		focusedPane:      "list",
		progress:         progress.New(progress.WithDefaultGradient()),
		subProgress:      0,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, checkScrapingStatus())
}

func (m *Model) setViewportSizeAndContent() {
	// Outer box target widths (including border + padding)
	listOuterWidth := m.width / 3
	if listOuterWidth < 30 {
		listOuterWidth = 30
	}
	detailsOuterWidth := 2*m.width/3 - 4
	if detailsOuterWidth < 40 {
		detailsOuterWidth = 40
	}
	outerHeight := m.height - 4
	if outerHeight < 10 {
		outerHeight = 10
	}

	// lipgloss box has 1-char border and padding (Y=1, X=2)
	const border = 1
	const paddingX = 2
	const paddingY = 1
	frameW := 2*border + 2*paddingX
	frameH := 2*border + 2*paddingY

	listInnerW := listOuterWidth - frameW
	if listInnerW < 1 {
		listInnerW = 1
	}
	detailsInnerW := detailsOuterWidth - frameW
	if detailsInnerW < 1 {
		detailsInnerW = 1
	}
	innerH := outerHeight - frameH
	if innerH < 1 {
		innerH = 1
	}

	// Size the list and details viewport to inner content box
	m.jobList.SetWidth(listInnerW)
	m.jobList.SetHeight(innerH)
	m.viewport.Width = detailsInnerW
	m.viewport.Height = innerH
	m.viewport.MouseWheelEnabled = true
	// Position from top: since results view starts at row 0 and we render the
	// viewport inside a lipgloss box with 1 border and 1 padding on top.
	m.viewport.YPosition = 1 + 1

	if m.selectedJob != nil {
		m.viewport.SetContent(buildDetailsText(*m.selectedJob, m.viewport.Width))
	}
}

// wrapText performs a simple word-wrapping on rune boundaries, preferring
// breaks at whitespace and falling back to hard breaks when long words exceed
// the given width.
func wrapText(text string, width int) string {
	if width <= 0 {
		return text
	}
	var out strings.Builder
	lines := strings.Split(text, "\n")
	for li, line := range lines {
		runes := []rune(line)
		if len(runes) == 0 {
			if li < len(lines)-1 {
				out.WriteString("\n")
			}
			continue
		}
		start := 0
		for start < len(runes) {
			end := start + width
			if end >= len(runes) {
				out.WriteString(string(runes[start:]))
				break
			}
			// try to break at last space within the width
			breakPos := -1
			for i := end - 1; i >= start; i-- {
				if unicode.IsSpace(runes[i]) {
					breakPos = i
					break
				}
			}
			if breakPos == -1 {
				// hard wrap
				out.WriteString(string(runes[start:end]))
				out.WriteString("\n")
				start = end
			} else {
				out.WriteString(string(runes[start:breakPos]))
				out.WriteString("\n")
				// skip following spaces
				next := breakPos
				for next < len(runes) && unicode.IsSpace(runes[next]) {
					next++
				}
				start = next
			}
		}
		if li < len(lines)-1 {
			out.WriteString("\n")
		}
	}
	return out.String()
}

func buildDetailsText(j models.Job, width int) string {
	if width < 1 {
		width = 1
	}
	clean := format.HTMLToText(j.Description)

	wrap := func(text string) string { return wrapText(text, width) }

	var b strings.Builder
	b.WriteString(titleStyle.Render(j.Title))
	b.WriteString("\n\n")
	b.WriteString(wrap(fmt.Sprintf("Location: %s", j.Location)))
	b.WriteString("\n")
	b.WriteString(wrap(fmt.Sprintf("Experience: %s", j.Experience)))
	b.WriteString("\n\n")
	b.WriteString("Description:\n")
	b.WriteString(wrap(clean))
	b.WriteString("\n\n")
	b.WriteString(wrap(fmt.Sprintf("Apply: %s", j.Link)))
	return b.String()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case scrapingCompleteMsg:
		if !m.scrapingComplete {
			m.scrapingComplete = true
			m.state = "search"
			return m, textinput.Blink
		}

	case scrapingStatusMsg:
		m.scrapingStatus = msg.message
		m.progressCurrent = msg.current
		m.progressTotal = msg.total
		m.subProgress = msg.subProgress
		m.feed = msg.feed
		if !m.scrapingComplete && m.state == "loading" {
			return m, tea.Tick(1*time.Second, func(time.Time) tea.Msg {
				return checkScrapingStatus()()
			})
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "tab", "right":
			if m.state == "results" {
				m.focusedPane = "details"
				return m, nil
			}
		case "left":
			if m.state == "results" {
				m.focusedPane = "list"
				return m, nil
			}
		case "enter":
			if m.state == "search" {
				q := strings.TrimSpace(m.textInput.Value())
				if q != "" {
					m.history = append(m.history, q)
					m.historyIdx = -1
				}
				if strings.HasPrefix(q, "/fetch") {
					m.scrapingComplete = false
					m.scrapingStatus = "Starting job fetching..."
					m.state = "loading"
					go func() { scrape.ScrapeAll(m.db) }()
					m.textInput.Reset()
					return m, checkScrapingStatus()
				}

				results := search.SearchJobsBoolean(m.db, m.textInput.Value())

				items := make([]list.Item, len(results))
				for i, job := range results {
					items[i] = jobItem{job: job}
				}

				listWidth := m.width / 3
				if listWidth < 30 {
					listWidth = 30
				}
				listHeight := m.height - 4
				if listHeight < 10 {
					listHeight = 10
				}

				delegate := list.NewDefaultDelegate()
				delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Foreground(selected)
				delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Foreground(selected)
				delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.BorderForeground(selected)
				delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.BorderForeground(selected)
				l := list.New(items, delegate, listWidth, listHeight)
				l.SetShowHelp(true)
				l.SetShowStatusBar(false)
				l.SetShowTitle(false)

				m.jobList = l
				m.state = "results"
				m.focusedPane = "list"

				if len(results) > 0 {
					m.selectedJob = &results[0]
				} else {
					m.selectedJob = nil
				}
				m.setViewportSizeAndContent()

				return m, nil
			}
		case "esc":
			if m.state == "results" {
				m.state = "search"
				m.textInput.Reset()
				return m, textinput.Blink
			}
		case "f":
			if m.state == "results" {
				go func() {
					scrape.ScrapeAll(m.db)
				}()
			}
		case "/fetch":
			if m.state == "search" {
				go func() {
					scrape.ScrapeAll(m.db)
				}()
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		inputWidth := msg.Width - 10
		if inputWidth < 20 {
			inputWidth = 20
		}
		m.textInput.Width = inputWidth
		m.progress.Width = m.width/2 - 4

		if m.state == "results" {
			oldYOffset := m.viewport.YOffset
			m.setViewportSizeAndContent()
			// try to preserve scroll position after resize
			m.viewport.YOffset = oldYOffset
		}
	}

	if m.state == "search" {
		m.textInput, cmd = m.textInput.Update(msg)
		return m, cmd
	}

	if m.state == "results" {
		// Always update the list first
		var cmds []tea.Cmd
		var c tea.Cmd
		m.jobList, c = m.jobList.Update(msg)
		cmds = append(cmds, c)
		if i, ok := m.jobList.SelectedItem().(jobItem); ok {
			// On selection change, update content and reset scroll
			if m.selectedJob == nil || m.selectedJob.ID != i.job.ID {
				m.selectedJob = &i.job
				m.viewport.SetContent(buildDetailsText(i.job, m.viewport.Width))
				m.viewport.YOffset = 0
			}
		}

		// Route paging/arrow keys to the viewport when details pane is focused
		if km, ok := msg.(tea.KeyMsg); ok {
			switch km.Type {
			case tea.KeyPgDown, tea.KeyPgUp, tea.KeyHome, tea.KeyEnd:
				var c2 tea.Cmd
				m.viewport, c2 = m.viewport.Update(msg)
				cmds = append(cmds, c2)
			case tea.KeyDown, tea.KeyUp:
				if m.focusedPane == "details" {
					var c2 tea.Cmd
					m.viewport, c2 = m.viewport.Update(msg)
					cmds = append(cmds, c2)
				}
			}
		}
		// Route mouse wheel to viewport
		if _, ok := msg.(tea.MouseMsg); ok {
			var c3 tea.Cmd
			m.viewport, c3 = m.viewport.Update(msg)
			cmds = append(cmds, c3)
		}
		return m, tea.Batch(cmds...)
	}

	return m, nil
}

func (m Model) View() string {
	if m.err != nil {
		return fmt.Sprintf("Error: %v\n", m.err)
	}

	switch m.state {
	case "loading":
		sources := []string{"RemoteOK\n", "Remotive\n", "LinkedIn\n"}
		var progressBars strings.Builder
		barLength := 40
		filledStyle := lipgloss.NewStyle().Foreground(highlight)
		emptyStyle := lipgloss.NewStyle().Foreground(subtle)
		for i, name := range sources {
			prog := 0.0
			if i < m.progressCurrent {
				prog = 1.0
			} else if i > m.progressCurrent {
				prog = 0.0
			} else {
				prog = m.subProgress
			}
			filled := int(float64(barLength)*prog + 0.5)
			barFilled := strings.Repeat("•", filled)
			barEmpty := strings.Repeat("○", barLength-filled)
			bar := filledStyle.Render(barFilled) + emptyStyle.Render(barEmpty)
			progressBars.WriteString(fmt.Sprintf("%s\n", name))
			for row := 0; row < 2; row++ {
				progressBars.WriteString(bar + "\n")
			}
			progressBars.WriteString("\n")
		}
		progressView := progressBars.String()

		feedView := ""
		if len(m.feed) > 0 {
			feedView = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(subtle).
				Padding(1, 2).
				Render(strings.Join(m.feed, "\n"))
		}

		loadingContent := lipgloss.JoinVertical(lipgloss.Center,
			titleStyle.Render("Job Search"),
			"",
			helpStyle.Render("🔄 "+m.scrapingStatus+"\n"),
			progressView,
			"",
			feedView,
			helpStyle.Render("Please wait for fetching to complete..."),
			"",
			helpStyle.Render("Ctrl+c to quit"),
		)

		centered := lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, loadingContent)
		return centered

	case "search":
		searchBoxStyle := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(highlight).
			Padding(1, 2).
			Width(m.width - 10)

		if m.width < 60 {
			searchBoxStyle = searchBoxStyle.Width(m.width - 4)
		}

		return lipgloss.JoinVertical(lipgloss.Center,
			titleStyle.Render("Job Search"),
			"",
			searchBoxStyle.Render(m.textInput.View()),
			"",
			helpStyle.Render("Enter to search • Ctrl+c to quit"),
		)

	case "results":
		listWidth := m.width / 3
		if listWidth < 30 {
			listWidth = 30
		}
		detailsWidth := 2*m.width/3 - 4
		if detailsWidth < 40 {
			detailsWidth = 40
		}

		dynamicListStyle := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(subtle).
			Padding(1, 2).
			Width(listWidth)

		dynamicDetailsStyle := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(subtle).
			Padding(1, 2).
			Width(detailsWidth)

		return lipgloss.JoinHorizontal(lipgloss.Left,
			dynamicListStyle.Render(m.jobList.View()),
			dynamicDetailsStyle.Render(m.viewport.View()),
		)
	}

	return ""
}
