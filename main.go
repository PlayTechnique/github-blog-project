package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	// Parse flags
	sinceStr := flag.String("since", "", "Only fetch posts after this date (format: YYYY-MM-DD, default: 2 years ago)")
	outputDir := flag.String("output", "./posts", "Output directory for markdown files")
	concurrency := flag.Int("concurrency", 5, "Number of concurrent fetches")
	dryRun := flag.Bool("dry-run", false, "List posts that would be fetched without downloading")
	flag.Parse()

	// Parse since date
	var since time.Time
	if *sinceStr == "" {
		since = time.Now().AddDate(-2, 0, 0) // Default: 2 years ago
	} else {
		var err error
		since, err = time.Parse("2006-01-02", *sinceStr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: invalid date format %q, use YYYY-MM-DD\n", *sinceStr)
			os.Exit(1)
		}
	}

	fmt.Printf("Fetching GitHub Blog posts since %s\n", since.Format("2006-01-02"))
	fmt.Println()

	// Fetch all posts
	posts, err := FetchAllPosts(since, func(page, count int) {
		fmt.Printf("\rFetching page %d... (%d posts found)", page, count)
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "\nError fetching posts: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("\rFound %d posts                              \n\n", len(posts))

	// Filter posts to only those after since date
	var filteredPosts []Post
	for _, post := range posts {
		if post.Date.IsZero() || !post.Date.Before(since) {
			filteredPosts = append(filteredPosts, post)
		}
	}

	if len(filteredPosts) == 0 {
		fmt.Println("No posts found in the specified date range.")
		return
	}

	// Dry run mode
	if *dryRun {
		fmt.Printf("Would download %d posts:\n\n", len(filteredPosts))
		for _, post := range filteredPosts {
			dateStr := "unknown date"
			if !post.Date.IsZero() {
				dateStr = post.Date.Format("2006-01-02")
			}
			fmt.Printf("  [%s] %s\n", dateStr, post.Title)
			fmt.Printf("           %s\n", post.URL)
		}
		return
	}

	// Create output directory
	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating output directory: %v\n", err)
		os.Exit(1)
	}

	// Process posts
	fmt.Printf("Downloading %d posts with %d concurrent workers...\n\n", len(filteredPosts), *concurrency)

	successful, errors := ProcessPosts(filteredPosts, *concurrency, *outputDir, func(completed, total int, title string) {
		fmt.Printf("\r[%d/%d] Downloaded: %s", completed, total, truncate(title, 50))
		// Clear rest of line
		fmt.Print("                              ")
	})

	fmt.Println()
	fmt.Println()
	fmt.Printf("Summary: %d posts downloaded, %d errors\n", successful, len(errors))

	if len(errors) > 0 {
		fmt.Println("\nErrors:")
		for _, err := range errors {
			fmt.Printf("  - %v\n", err)
		}
	}

	fmt.Printf("\nOutput directory: %s\n", *outputDir)
}

// truncate truncates a string to maxLen characters
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
