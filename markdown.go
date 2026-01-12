package main

import (
	"fmt"
	"strings"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
)

// ConvertToMarkdown converts HTML content to markdown with frontmatter
func ConvertToMarkdown(html string, post Post) (string, error) {
	markdown, err := htmltomarkdown.ConvertString(html)
	if err != nil {
		return "", fmt.Errorf("converting HTML to markdown: %w", err)
	}

	// Clean up the markdown
	markdown = cleanMarkdown(markdown)

	// Build frontmatter
	frontmatter := buildFrontmatter(post)

	return frontmatter + markdown, nil
}

// buildFrontmatter creates YAML frontmatter for the post
func buildFrontmatter(post Post) string {
	var sb strings.Builder
	sb.WriteString("---\n")
	sb.WriteString(fmt.Sprintf("title: %q\n", post.Title))
	if !post.Date.IsZero() {
		sb.WriteString(fmt.Sprintf("date: %s\n", post.Date.Format("2006-01-02")))
	}
	sb.WriteString(fmt.Sprintf("url: %s\n", post.URL))
	if post.Category != "" {
		sb.WriteString(fmt.Sprintf("category: %s\n", post.Category))
	}
	sb.WriteString("---\n\n")
	return sb.String()
}

// cleanMarkdown cleans up conversion artifacts
func cleanMarkdown(markdown string) string {
	lines := strings.Split(markdown, "\n")
	var cleaned []string
	emptyCount := 0

	for _, line := range lines {
		// Trim trailing whitespace
		line = strings.TrimRight(line, " \t")

		// Collapse multiple empty lines
		if line == "" {
			emptyCount++
			if emptyCount <= 2 {
				cleaned = append(cleaned, line)
			}
		} else {
			emptyCount = 0
			cleaned = append(cleaned, line)
		}
	}

	result := strings.Join(cleaned, "\n")

	// Remove common artifacts
	result = strings.TrimSpace(result)

	return result
}
