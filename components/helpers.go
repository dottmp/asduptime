package components

import (
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dottmp/asduptime/db"
)

const originalRepo = "https://github.com/dottmp/asduptime"

// FooterLinks holds the repositories shown in the footer.
type FooterLinks struct {
	Original string
	Modified string
}

// FooterLinksFor builds the footer links from SOURCE_REPO.
func FooterLinksFor(raw string) (links FooterLinks, ok bool) {
	links.Original = originalRepo

	repo := strings.TrimRight(strings.TrimSpace(raw), "/")
	if repo == "" {
		return links, true
	}

	parsed, err := url.Parse(repo)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return links, false
	}

	links.Modified = repo

	return links, true
}

func (l FooterLinks) Repo() string {
	if l.Modified != "" {
		return l.Modified
	}

	return l.Original
}

type intervalOption struct {
	Value    string
	Label    string
	Selected bool
}

// intervalOptions returns the allowed intervals, always including the current one
func intervalOptions(current int) []intervalOption {
	values := make([]int, 0, len(db.Intervals)+1)
	values = append(values, db.Intervals...)

	if !slices.Contains(values, current) {
		values = append(values, current)
	}

	options := make([]intervalOption, 0, len(values))
	for _, seconds := range values {
		options = append(options, intervalOption{
			Value:    strconv.Itoa(seconds),
			Label:    intervalLabel(seconds),
			Selected: seconds == current,
		})
	}

	return options
}

// intervalLabel formats seconds as 30s, 5m or 1h
func intervalLabel(seconds int) string {
	switch {
	case seconds >= 3600 && seconds%3600 == 0:
		return fmt.Sprintf("%dh", seconds/3600)
	case seconds >= 60 && seconds%60 == 0:
		return fmt.Sprintf("%dm", seconds/60)
	default:
		return fmt.Sprintf("%ds", seconds)
	}
}

func statusClass(status string) string {
	switch status {
	case "up":
		return "status status--up"
	case "down":
		return "status status--down"
	default:
		return "status status--unknown"
	}
}

// padHistory right-aligns checks into a fixed-width strip
func padHistory(checks []string) []string {
	const n = 40

	out := make([]string, n)
	for i := range out {
		out[i] = "unknown"
	}

	if len(checks) > n {
		checks = checks[len(checks)-n:]
	}

	copy(out, checks)

	return out
}

func getCopyRightYear() int {
	year := time.Now().Year()
	return year
}
