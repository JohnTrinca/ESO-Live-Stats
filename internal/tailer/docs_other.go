//go:build !windows

package tailer

// documentsDir: fuori da Windows si usa ~/Documents (vedi CandidatePaths).
func documentsDir() string { return "" }
