package scrape

import "sync"

var (
	mu              sync.RWMutex
	complete        bool
	status          = "Starting scraping..."
	progressCurrent int
	progressTotal   int
	feed            []string
	subProgress     float64
)

func Reset() {
	mu.Lock()
	complete = false
	status = "Initializing scraping process..."
	subProgress = 0
	mu.Unlock()
}

func MarkComplete() {
	mu.Lock()
	complete = true
	mu.Unlock()
}

func SetStatus(s string) {
	mu.Lock()
	status = s
	mu.Unlock()
}

func SetProgress(current, total int, s string) {
	mu.Lock()
	progressCurrent = current
	progressTotal = total
	status = s
	mu.Unlock()
}

func AddFeed(msg string) {
	mu.Lock()
	feed = append([]string{msg}, feed...)
	if len(feed) > 10 {
		feed = feed[:10]
	}
	mu.Unlock()
}

func SetSubProgress(sub float64) {
	mu.Lock()
	subProgress = sub
	mu.Unlock()
}

func Status() (bool, string) {
	mu.RLock()
	defer mu.RUnlock()
	return complete, status
}

func GetStatus() (bool, string, int, int, []string, float64) {
	mu.RLock()
	defer mu.RUnlock()
	f := make([]string, len(feed))
	copy(f, feed)
	return complete, status, progressCurrent, progressTotal, f, subProgress
}
