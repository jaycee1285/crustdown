package viewer

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// LinkHintState manages the link hint overlay.
type LinkHintState struct {
	Active bool
	Links  []ExtractedLink
	Labels map[string]int // label -> index into Links
	Typed  string         // characters typed so far
}

// GenerateLabels creates two-character labels for all links.
// Labels are: aa, ab, ac, ... az, ba, bb, ...
func GenerateLabels(count int) []string {
	labels := make([]string, 0, count)
	for i := 0; i < count; i++ {
		first := 'a' + rune(i/26)
		second := 'a' + rune(i%26)
		if first > 'z' {
			break
		}
		labels = append(labels, string([]rune{first, second}))
	}
	return labels
}

// NewLinkHintState creates a new link hint state from extracted links.
func NewLinkHintState(links []ExtractedLink) LinkHintState {
	labels := GenerateLabels(len(links))
	labelMap := make(map[string]int, len(labels))
	for i, label := range labels {
		if i < len(links) {
			labelMap[label] = i
		}
	}
	return LinkHintState{
		Active: true,
		Links:  links,
		Labels: labelMap,
	}
}

// HandleKey processes a keypress in link hint mode.
// Returns: (selected link URL or "", should exit hint mode)
func (s *LinkHintState) HandleKey(key string) (string, bool) {
	if key == "esc" {
		return "", true
	}

	if len(key) != 1 || key[0] < 'a' || key[0] > 'z' {
		return "", false
	}

	s.Typed += key

	if len(s.Typed) == 2 {
		if idx, ok := s.Labels[s.Typed]; ok && idx < len(s.Links) {
			return s.Links[idx].URL, true
		}
		// Invalid label, exit
		return "", true
	}

	return "", false
}

// FilteredLabels returns labels that match the typed prefix.
func (s *LinkHintState) FilteredLabels() map[string]int {
	if s.Typed == "" {
		return s.Labels
	}
	filtered := make(map[string]int)
	for label, idx := range s.Labels {
		if strings.HasPrefix(label, s.Typed) {
			filtered[label] = idx
		}
	}
	return filtered
}

// RenderOverlay modifies the rendered content to show link hint labels.
func RenderOverlay(content string, links []ExtractedLink, labels map[string]int, hintStyle lipgloss.Style, viewportOffset, viewportHeight int) string {
	if len(links) == 0 {
		return content
	}

	lines := strings.Split(content, "\n")

	// Build reverse map: index -> label
	indexToLabel := make(map[int]string)
	for label, idx := range labels {
		indexToLabel[idx] = label
	}

	// For each link, try to find its text in the rendered content
	// and prepend the hint label
	for i, link := range links {
		label, ok := indexToLabel[i]
		if !ok {
			continue
		}

		styledLabel := hintStyle.Render("[" + label + "]")

		// Search for the link text in visible lines
		searchText := link.Text
		if searchText == "" {
			searchText = link.URL
		}

		for lineIdx := range lines {
			// Check if this line contains the link text
			if strings.Contains(stripAnsi(lines[lineIdx]), searchText) {
				// Insert the label before the link text
				lines[lineIdx] = styledLabel + " " + lines[lineIdx]
				break
			}
		}
	}

	return strings.Join(lines, "\n")
}

// stripAnsi removes ANSI escape sequences from a string (simple approximation).
func stripAnsi(s string) string {
	var result strings.Builder
	inEscape := false
	for _, r := range s {
		if r == '\033' {
			inEscape = true
			continue
		}
		if inEscape {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEscape = false
			}
			continue
		}
		result.WriteRune(r)
	}
	return result.String()
}
