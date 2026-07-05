package tui

import "fmt"

func StatusLine(label string, value any) string {
	return fmt.Sprintf("%s: %v", label, value)
}
