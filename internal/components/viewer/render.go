package viewer

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"go.abhg.dev/goldmark/frontmatter"
)

// Heading represents a document heading extracted from the AST.
type Heading struct {
	Level int
	Text  string
	ID    string
	Line  int // source line number
}

// ExtractedLink represents a link found in the document.
type ExtractedLink struct {
	Text string
	URL  string
	Line int // source line number
}

// RenderResult holds the output of rendering markdown.
type RenderResult struct {
	Content  string
	Headings []Heading
	Links    []ExtractedLink
}

var frontMatterRe = regexp.MustCompile(`(?s)\A---\n.*?\n---\n*`)

// stripFrontMatter removes YAML front matter from markdown content.
func stripFrontMatter(source string) string {
	return frontMatterRe.ReplaceAllString(source, "")
}

// RenderMarkdown parses markdown for structure (headings, links) and renders to styled ANSI.
func RenderMarkdown(source string, width int, darkMode bool) RenderResult {
	// Strip front matter for display
	stripped := stripFrontMatter(source)

	// Parse AST with goldmark for structural extraction
	md := goldmark.New(
		goldmark.WithExtensions(&frontmatter.Extender{}),
	)
	reader := text.NewReader([]byte(source))
	doc := md.Parser().Parse(reader)

	headings := extractHeadings(doc, []byte(source))
	links := extractLinks(doc, []byte(source))

	// Render with glamour
	var styleOption glamour.TermRendererOption
	if darkMode {
		styleOption = glamour.WithStandardStyle("dark")
	} else {
		styleOption = glamour.WithStandardStyle("light")
	}

	renderer, err := glamour.NewTermRenderer(
		styleOption,
		glamour.WithWordWrap(width),
		glamour.WithPreservedNewLines(),
	)
	if err != nil {
		return RenderResult{Content: stripped, Headings: headings, Links: links}
	}

	rendered, err := renderer.Render(stripped)
	if err != nil {
		return RenderResult{Content: stripped, Headings: headings, Links: links}
	}

	// Trim trailing whitespace
	rendered = strings.TrimRight(rendered, "\n")

	return RenderResult{Content: rendered, Headings: headings, Links: links}
}

// extractHeadings walks the AST and collects headings.
func extractHeadings(doc ast.Node, source []byte) []Heading {
	var headings []Heading
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if h, ok := n.(*ast.Heading); ok {
			var buf bytes.Buffer
			for c := h.FirstChild(); c != nil; c = c.NextSibling() {
				if t, ok := c.(*ast.Text); ok {
					buf.Write(t.Segment.Value(source))
				}
			}
			text := buf.String()
			headings = append(headings, Heading{
				Level: h.Level,
				Text:  text,
				ID:    slugify(text),
				Line:  headingLineNumber(source, h),
			})
		}
		return ast.WalkContinue, nil
	})
	return headings
}

// extractLinks walks the AST and collects links.
func extractLinks(doc ast.Node, source []byte) []ExtractedLink {
	var links []ExtractedLink
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if link, ok := n.(*ast.Link); ok {
			var buf bytes.Buffer
			for c := link.FirstChild(); c != nil; c = c.NextSibling() {
				if t, ok := c.(*ast.Text); ok {
					buf.Write(t.Segment.Value(source))
				}
			}
			links = append(links, ExtractedLink{
				Text: buf.String(),
				URL:  string(link.Destination),
				Line: linkLineNumber(source, link),
			})
		}
		if link, ok := n.(*ast.AutoLink); ok {
			url := string(link.URL(source))
			links = append(links, ExtractedLink{
				Text: url,
				URL:  url,
				Line: linkLineNumber(source, link),
			})
		}
		return ast.WalkContinue, nil
	})
	return links
}

// headingLineNumber returns the 0-based line number for a heading node.
func headingLineNumber(source []byte, h *ast.Heading) int {
	if h.Lines().Len() == 0 {
		return 0
	}
	seg := h.Lines().At(0)
	return bytes.Count(source[:seg.Start], []byte("\n"))
}

// linkLineNumber gets the line number for an inline node.
func linkLineNumber(source []byte, n ast.Node) int {
	if n.ChildCount() > 0 {
		if t, ok := n.FirstChild().(*ast.Text); ok {
			return bytes.Count(source[:t.Segment.Start], []byte("\n"))
		}
	}
	return 0
}

// slugify converts heading text to a URL-safe ID.
func slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			return r
		}
		if r == ' ' || r == '-' {
			return '-'
		}
		return -1
	}, s)
	return strings.Trim(s, "-")
}
