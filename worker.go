package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// WorkResult contains the result of processing a single post
type WorkResult struct {
	Post  Post
	Error error
}

// ProcessPosts processes all posts concurrently with the given concurrency level
func ProcessPosts(posts []Post, concurrency int, outputDir string, onProgress func(completed, total int, title string)) (int, []error) {
	jobs := make(chan Post, len(posts))
	results := make(chan WorkResult, len(posts))

	// Start workers
	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for post := range jobs {
				err := processPost(post, outputDir)
				results <- WorkResult{Post: post, Error: err}
				time.Sleep(150 * time.Millisecond) // Rate limiting
			}
		}(i)
	}

	// Send jobs
	for _, post := range posts {
		jobs <- post
	}
	close(jobs)

	// Wait for workers and close results
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	var errors []error
	completed := 0
	total := len(posts)

	for result := range results {
		completed++
		if result.Error != nil {
			errors = append(errors, fmt.Errorf("%s: %w", result.Post.Title, result.Error))
		}
		if onProgress != nil {
			onProgress(completed, total, result.Post.Title)
		}
	}

	return completed - len(errors), errors
}

// processPost fetches, converts, and writes a single post
func processPost(post Post, outputDir string) error {
	// Fetch content
	html, err := FetchPostContent(post.URL)
	if err != nil {
		return fmt.Errorf("fetching content: %w", err)
	}

	// Convert to markdown
	markdown, err := ConvertToMarkdown(html, post)
	if err != nil {
		return fmt.Errorf("converting to markdown: %w", err)
	}

	// Generate filename
	filename := generateFilename(post)
	filepath := filepath.Join(outputDir, filename)

	// Write file
	if err := os.WriteFile(filepath, []byte(markdown), 0644); err != nil {
		return fmt.Errorf("writing file: %w", err)
	}

	return nil
}

// generateFilename creates a filename like 2025-12-04-how-to-debug-faster.md
func generateFilename(post Post) string {
	datePrefix := "0000-00-00"
	if !post.Date.IsZero() {
		datePrefix = post.Date.Format("2006-01-02")
	}
	return fmt.Sprintf("%s-%s.md", datePrefix, post.Slug)
}
