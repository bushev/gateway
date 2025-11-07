package metrics_tracker

import "log"

type MetricsTracker interface {
	Track(url string, userID int)
}

type Metrics struct {
	contentEdits int
	activeUsers  map[int]bool
}

func (m *Metrics) Track(url string, userID int) {
	if m.activeUsers == nil {
		m.activeUsers = make(map[int]bool)
	}

	if contains(url, "api/fs/file/content_v3") {
		m.contentEdits++
	}

	m.activeUsers[userID] = true

	log.Printf("Metrics: edits=%d, users=%d", m.contentEdits, len(m.activeUsers))
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && s[:len(substr)] == substr
}

// TODO: Accumulate metrics and dump once a minute
