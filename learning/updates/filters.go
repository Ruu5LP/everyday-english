package updates

import (
	"strings"
)

func excluded(title string) bool {
	title = strings.ToLower(title)
	for _, word := range []string{"toeic", "toefl", "ielts", "versant", "英検", "資格試験", "試験対策", "受験"} {
		if strings.Contains(title, word) {
			return true
		}
	}
	return false
}
