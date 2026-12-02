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

// intOptions returns choices for a numeric setting, always including the current one.
func intOptions(values []int, current int, label func(int) string) []intervalOption {
	usable := make([]int, 0, len(values)+1)
	usable = append(usable, values...)

	if !slices.Contains(usable, current) {
		usable = append(usable, current)
	}

	options := make([]intervalOption, 0, len(usable))
	for _, value := range usable {
		options = append(options, intervalOption{
			Value:    strconv.Itoa(value),
			Label:    label(value),
			Selected: value == current,
		})
	}

	return options
}

// intervalOptions returns the allowed check intervals.
func intervalOptions(current int) []intervalOption {
	return intOptions(db.Intervals, current, intervalLabel)
}

// timeoutOptions returns the allowed request timeouts.
func timeoutOptions(current int) []intervalOption {
	return intOptions(db.Timeouts, current, intervalLabel)
}

// retryOptions returns the allowed retry counts.
func retryOptions(current int) []intervalOption {
	return intOptions(db.Retries, current, strconv.Itoa)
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

// responseTimeLabel shows the last check duration, or a dash before the first check.
func responseTimeLabel(m db.MonitorStatus) string {
	if m.Status == "unknown" || m.CheckedAt == "" {
		return "—"
	}

	return fmt.Sprintf("%dms", m.ResponseTimeMS)
}

// checkedAtTitle formats a sqlite timestamp (UTC) as the local time a check ran.
func checkedAtTitle(raw string) string {
	if raw == "" {
		return ""
	}

	checked, err := time.Parse("2006-01-02 15:04:05", raw)
	if err != nil {
		return raw
	}

	return "last checked " + checked.Local().Format("2006-01-02 15:04:05 MST")
}

// historyChar is the fixed-width glyph for a check status.
func historyChar(status string) string {
	switch status {
	case "up":
		return "#"
	case "down":
		return "#"
	default:
		return "."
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
