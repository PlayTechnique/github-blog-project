# GitHub Blog Scraper

## Goal

Build a Go CLI tool that downloads all GitHub Blog posts from the last 2 years and saves them as markdown files suitable for uploading to a Claude Project.

## Technical Decisions

- **Language**: Go
- **Output Format**: Individual `.md` files, one per post
- **Concurrency**: Use a worker pool (5-10 concurrent fetches) with rate limiting to be polite

## Blog Structure

- Post listing pages: `https://github.blog/latest/page/{N}/`
- Total pages: 189 (but we only need ~2 years back)
- Each listing page contains ~20 post links with titles and dates
- Individual posts are at URLs like `https://github.blog/ai-and-ml/github-copilot/some-post-title/`

## CLI Interface

```
github-blog-scraper [flags]

Flags:
  --since string    Only fetch posts after this date (default: 2 years ago) (format: YYYY-MM-DD)
  --output string   Output directory for markdown files (default: ./posts)
  --concurrency int Number of concurrent fetches (default: 5)
  --dry-run         List posts that would be fetched without downloading
```

## Implementation Steps

### 1. Project Setup

- Initialize Go module
- Organize code however makes sense (single file is fine for a tool this size, or split into packages)

### 2. Listing Page Scraper

Implement a function to:
- Fetch `https://github.blog/latest/page/{N}/`
- Parse the HTML to extract for each post:
  - URL (from the `<a>` link)
  - Title
  - Date (parse from the visible date string like "December 9, 2025")
  - Category (optional, from the category link)
- Paginate through pages until posts are older than `--since` date

### 3. Post Content Scraper

Implement a function to:
- Fetch individual post URL
- Extract the main article content (look for `<article>` or main content div)
- Strip navigation, headers, footers, related posts, newsletter signup, etc.
- Preserve:
  - Headings
  - Paragraphs
  - Code blocks (important for a dev blog!)
  - Lists
  - Images (as markdown image links)
  - Links

### 4. Markdown Conversion

- Convert cleaned HTML to markdown
- Add YAML frontmatter to each file:
  ```yaml
  ---
  title: "Post Title Here"
  date: 2025-12-09
  url: https://github.blog/...
  category: AI & ML
  ---
  ```
- Clean up any conversion artifacts

### 5. Main CLI

- Parse flags
- Create output directory if needed
- Crawl listing pages to build post list (with progress output)
- Filter to posts within date range
- If `--dry-run`, print list and exit
- Otherwise, spawn worker pool to fetch posts concurrently
- Write each post to `{output}/{YYYY-MM-DD}-{slug}.md`
- Print summary: X posts downloaded, Y errors

### 6. Polish

- Add User-Agent header to requests (identify as a scraper, be polite)
- Add retry logic with backoff for failed requests
- Handle edge cases: posts with no date, malformed HTML, etc.
- Add a small delay between requests (100-200ms) to avoid hammering the server

## File Naming

Output files should be named: `{YYYY-MM-DD}-{slug}.md`

Where `slug` is derived from the URL path, e.g.:
- URL: `https://github.blog/ai-and-ml/github-copilot/how-to-debug-faster/`
- Filename: `2025-12-04-how-to-debug-faster.md`

## Success Criteria

1. Running `github-blog-scraper --since 2024-01-12` produces a directory of markdown files
2. Each file has proper frontmatter and readable content
3. Code blocks are preserved correctly
4. The tool completes in a reasonable time (~5-10 minutes for 2 years of posts)
5. Errors are logged but don't crash the whole run

## Notes

- The blog is WordPress-based, so HTML structure should be fairly consistent
- Be respectful: don't hammer the server, use reasonable concurrency
- Focus on content quality over speed — these files will be used as context for an LLM