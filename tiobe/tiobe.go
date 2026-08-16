// Package tiobe is the library behind the tiobe CLI.
package tiobe

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const DefaultUserAgent = "tiobe-cli/dev (+https://github.com/tamnd/tiobe-cli)"

type Config struct {
	BaseURL   string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
	UserAgent string
}

func DefaultConfig() Config {
	return Config{
		BaseURL:   "https://www.tiobe.com",
		Rate:      500 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
		UserAgent: DefaultUserAgent,
	}
}

type Client struct {
	cfg  Config
	http *http.Client
	last time.Time
}

func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

var (
	tableRe = regexp.MustCompile(`(?s)<table[^>]+id="([\w-]+)"[^>]*>(.*?)</table>`)
	rowRe   = regexp.MustCompile(`(?s)<tr[^>]*>(.*?)</tr>`)
	cellRe  = regexp.MustCompile(`(?s)<td[^>]*>(.*?)</td>`)
	tagRe   = regexp.MustCompile(`<[^>]+>`)
)

func cleanCell(s string) string {
	return strings.TrimSpace(tagRe.ReplaceAllString(s, ""))
}

// Index fetches the TIOBE programming language index page and returns
// entries from the top-20 table and the "other" (21-70) table.
func (c *Client) Index(ctx context.Context) ([]*Entry, error) {
	body, err := c.get(ctx, c.cfg.BaseURL+"/tiobe-index/")
	if err != nil {
		return nil, err
	}
	html := string(body)

	tables := make(map[string]string)
	for _, m := range tableRe.FindAllStringSubmatch(html, -1) {
		tables[m[1]] = m[2]
	}

	var entries []*Entry
	rank := 0

	// Top 20 table: cols = currentRank, prevRank, (icon), (icon), language, rating, change
	if top, ok := tables["top20"]; ok {
		for _, rowM := range rowRe.FindAllStringSubmatch(top, -1) {
			cells := cellRe.FindAllStringSubmatch(rowM[1], -1)
			if len(cells) < 7 {
				continue
			}
			cur, err := strconv.Atoi(cleanCell(cells[0][1]))
			if err != nil {
				continue
			}
			rank++
			e := &Entry{
				Rank:     cur,
				PrevRank: cleanCell(cells[1][1]),
				Language: cleanCell(cells[4][1]),
				Rating:   cleanCell(cells[5][1]),
				Change:   cleanCell(cells[6][1]),
			}
			entries = append(entries, e)
		}
	}

	// Other (21–70) table: cols = rank, language, rating
	if other, ok := tables["otherPL"]; ok {
		for _, rowM := range rowRe.FindAllStringSubmatch(other, -1) {
			cells := cellRe.FindAllStringSubmatch(rowM[1], -1)
			if len(cells) < 3 {
				continue
			}
			cur, err := strconv.Atoi(cleanCell(cells[0][1]))
			if err != nil {
				continue
			}
			rank++
			e := &Entry{
				Rank:     cur,
				PrevRank: "",
				Language: cleanCell(cells[1][1]),
				Rating:   cleanCell(cells[2][1]),
				Change:   "",
			}
			entries = append(entries, e)
		}
	}

	return entries, nil
}

func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, url)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("get %s: %w", url, lastErr)
}

func (c *Client) do(ctx context.Context, url string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("http %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// Stats returns aggregate statistics about the current TIOBE index.
func (c *Client) Stats(ctx context.Context) (*Info, error) {
	entries, err := c.Index(ctx)
	if err != nil {
		return nil, err
	}
	top := ""
	if len(entries) > 0 {
		top = entries[0].Language
	}
	return &Info{
		TotalLanguages: len(entries),
		TopLanguage:    top,
		SiteURL:        c.cfg.BaseURL,
		IndexURL:       c.cfg.BaseURL + "/tiobe-index/",
	}, nil
}
