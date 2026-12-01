package components

func statusClass(status string) string {
	switch status {
	case "up":
		return "status-up"
	case "down":
		return "status-down"
	default:
		return "dim"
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
