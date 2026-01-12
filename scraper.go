package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const (
	baseURL   = "https://github.blog"
	userAgent = "github-blog-scraper/1.0 (educational project)"
)

// Post represents a blog post with metadata
type Post struct {
	URL      string
	Title    string
	Date     time.Time
	Category string
	Slug     string
}

// httpClient is a shared client with timeout
var httpClient = &http.Client{
	Timeout: 30 * time.Second,
}

// fetchWithRetry fetches a URL with retry logic and exponential backoff
func fetchWithRetry(url string, maxRetries int) (*goquery.Document, error) {
	var lastErr error
	backoff := 1 * time.Second

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(backoff)
			backoff *= 2
		}

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, fmt.Errorf("creating request: %w", err)
		}
		req.Header.Set("User-Agent", userAgent)

		resp, err := httpClient.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("fetching %s: %w", url, err)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			lastErr = fmt.Errorf("fetching %s: status %d", url, resp.StatusCode)
			if resp.StatusCode >= 500 {
				continue // Retry on server errors
			}
			return nil, lastErr // Don't retry on client errors
		}

		doc, err := goquery.NewDocumentFromReader(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("parsing HTML from %s: %w", url, err)
		}
		return doc, nil
	}

	return nil, lastErr
}

// parseDate parses dates like "December 9, 2025" or "January 12, 2026"
func parseDate(dateStr string) (time.Time, error) {
	dateStr = strings.TrimSpace(dateStr)
	// Try common formats
	formats := []string{
		"January 2, 2006",
		"Jan 2, 2006",
		"2006-01-02",
	}
	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unable to parse date: %s", dateStr)
}

// extractSlug extracts the slug from a URL path
// e.g., /ai-and-ml/github-copilot/how-to-debug-faster/ -> how-to-debug-faster
func extractSlug(urlPath string) string {
	urlPath = strings.TrimSuffix(urlPath, "/")
	parts := strings.Split(urlPath, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return "untitled"
}

// extractCategory extracts category from URL path
// e.g., /ai-and-ml/github-copilot/how-to-debug-faster/ -> ai-and-ml
func extractCategory(urlPath string) string {
	parts := strings.Split(strings.TrimPrefix(urlPath, "/"), "/")
	if len(parts) > 0 && parts[0] != "" {
		// Convert "ai-and-ml" to "AI & ML" style
		cat := parts[0]
		cat = strings.ReplaceAll(cat, "-and-", " & ")
		cat = strings.ReplaceAll(cat, "-", " ")
		return strings.Title(cat)
	}
	return "Uncategorized"
}

// FetchListingPage fetches a single listing page and extracts posts
func FetchListingPage(page int) ([]Post, error) {
	url := fmt.Sprintf("%s/latest/page/%d/", baseURL, page)
	if page == 1 {
		url = fmt.Sprintf("%s/latest/", baseURL)
	}

	doc, err := fetchWithRetry(url, 3)
	if err != nil {
		return nil, err
	}

	var posts []Post

	// Find all post links - they use .post-card__link class
	doc.Find("a.post-card__link").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists {
			return
		}

		// Ensure it's a github.blog URL
		if !strings.HasPrefix(href, "https://github.blog/") {
			return
		}

		// Extract path from full URL
		urlPath := strings.TrimPrefix(href, "https://github.blog")

		// Skip category/tag pages (only 1-2 path segments)
		pathParts := strings.Split(strings.Trim(urlPath, "/"), "/")
		if len(pathParts) < 2 {
			return
		}

		title := strings.TrimSpace(s.Text())
		if title == "" {
			return
		}

		slug := extractSlug(urlPath)
		category := extractCategory(urlPath)

		post := Post{
			URL:      href,
			Title:    title,
			Slug:     slug,
			Category: category,
		}

		// Find the date - look in parent article.post-card container for time element
		parent := s.Closest("article.post-card")
		if parent.Length() == 0 {
			parent = s.Closest("article")
		}

		parent.Find("time[datetime]").Each(func(j int, t *goquery.Selection) {
			if !post.Date.IsZero() {
				return
			}
			if datetime, exists := t.Attr("datetime"); exists {
				if parsed, err := time.Parse("2006-01-02", datetime); err == nil {
					post.Date = parsed
				}
			}
		})

		posts = append(posts, post)
	})

	return posts, nil
}

// FetchAllPosts fetches all posts from listing pages until reaching the since date
func FetchAllPosts(since time.Time, onProgress func(page int, postCount int)) ([]Post, error) {
	var allPosts []Post
	page := 1
	maxPages := 200 // Safety limit

	for page <= maxPages {
		if onProgress != nil {
			onProgress(page, len(allPosts))
		}

		posts, err := FetchListingPage(page)
		if err != nil {
			// If we get an error on page > 1, we might have reached the end
			if page > 1 && strings.Contains(err.Error(), "status 404") {
				break
			}
			return nil, fmt.Errorf("fetching page %d: %w", page, err)
		}

		if len(posts) == 0 {
			break // No more posts
		}

		// Check if we've reached posts older than our cutoff
		foundOldPost := false
		for _, post := range posts {
			if post.Date.IsZero() {
				// Skip posts without dates - we can't determine if they're in range
				continue
			}
			if !post.Date.Before(since) {
				allPosts = append(allPosts, post)
			} else {
				foundOldPost = true
			}
		}

		// If we found any post older than our cutoff, stop paginating
		if foundOldPost {
			break
		}

		page++
		time.Sleep(150 * time.Millisecond) // Be polite
	}

	return allPosts, nil
}

// FetchPostContent fetches the HTML content of an individual post
func FetchPostContent(url string) (string, error) {
	doc, err := fetchWithRetry(url, 3)
	if err != nil {
		return "", err
	}

	// Try to find the main content area first (before removing elements)
	var content *goquery.Selection

	// Try various selectors for the main content, in order of specificity
	selectors := []string{
		"section.post__content",
		"article.post-content",
		".post__content",
		".post-content",
		"article .entry-content",
		".entry-content",
		"main article",
		"article",
	}

	for _, sel := range selectors {
		content = doc.Find(sel).First()
		if content.Length() > 0 {
			break
		}
	}

	if content == nil || content.Length() == 0 {
		// Fallback: get main content
		content = doc.Find("main")
		if content.Length() == 0 {
			content = doc.Find("body")
		}
	}

	// Remove unwanted elements from the content
	content.Find(".author-bio, .author-bio__content").Remove()
	content.Find(".post-content-cta").Remove()
	content.Find(".table-of-contents").Remove()
	content.Find("nav, aside").Remove()
	content.Find(".related-posts, .newsletter-signup, .social-share").Remove()
	content.Find("[class*='related'], [class*='newsletter'], [class*='signup']").Remove()
	content.Find("[class*='social'], [class*='share']").Remove()
	content.Find("script, style, noscript").Remove()

	html, err := content.Html()
	if err != nil {
		return "", fmt.Errorf("extracting HTML: %w", err)
	}

	return html, nil
}
