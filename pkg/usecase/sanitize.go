package usecase

import (
	"regexp"
	"strings"
)

var (
	reTag     = regexp.MustCompile(`<[^>]+>`)
	reEntity  = regexp.MustCompile(`&(amp|lt|gt|quot|#39);`)
	reControl = regexp.MustCompile(`[\x00-\x1f\x7f]`)
	reSpaces  = regexp.MustCompile(`\s{2,}`)
)

func sanitizeText(s string) string {
	s = reTag.ReplaceAllString(s, "")
	s = reEntity.ReplaceAllString(s, "")
	s = reControl.ReplaceAllString(s, "")
	s = reSpaces.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func sanitizeListEpisodes(resp *ListEpisodesResponse) {
	for _, e := range resp.Episodes {
		e.DisplayName = sanitizeText(e.DisplayName)
		e.Description = sanitizeText(e.Description)
	}
	for _, s := range resp.Series {
		s.DisplayName = sanitizeText(s.DisplayName)
		s.Description = sanitizeText(s.Description)
	}
	for _, s := range resp.Seasons {
		s.DisplayName = sanitizeText(s.DisplayName)
	}
}
