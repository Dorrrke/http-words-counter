package infrastructure

import (
	"regexp"
	"strings"
)

type Analyzer struct{}

func (a *Analyzer) CountWords(s string) int {
	return len(strings.Fields(s))
}

func (a *Analyzer) CountLinks(s string) int {
	re := regexp.MustCompile(`<a\s+href=`)
	return len(re.FindAllString(s, -1))
}
