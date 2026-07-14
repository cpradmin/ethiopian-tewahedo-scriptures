// gen.go — builds a single self-contained, zero-dependency index.html from the
// approved Ethiopian Tewahedo transliteration corpus. Reads canon.json (order,
// sections, titles) + books/<slug>.md (chapters/verses), inlines everything
// (data + CSS + JS) into one HTML file that opens in any browser, offline.
//
//	go run gen.go -src ~/bailey-home/bible/ethiopian-complete -out index.html
//
// Stdlib only. The OUTPUT has no dependencies of any kind.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type canonBook struct {
	N       int    `json:"n"`
	Slug    string `json:"slug"`
	Title   string `json:"title"`
	Section string `json:"section"`
}
type canonFile struct {
	Tradition string      `json:"tradition"`
	Books     []canonBook `json:"books"`
}

// outBook is the compact shape embedded in the page.
type outBook struct {
	N        int        `json:"n"`
	Slug     string     `json:"slug"`
	Title    string     `json:"title"`
	Section  string     `json:"section"`
	Chapters [][]string `json:"chapters"` // chapters -> verses (verse text, index 0 = verse 1)
}

var (
	chapRe  = regexp.MustCompile(`^##\s+Chapter\s+(\d+)`)
	verseRe = regexp.MustCompile(`^\*\*(\d+)\*\*\s*(.*)$`)
)

// parseBook turns one book markdown file into ordered chapters of verses.
func parseBook(path string) ([][]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var chapters [][]string
	var cur []string // verses of current chapter, by verse number
	curMax := 0
	flush := func() {
		if cur != nil {
			chapters = append(chapters, cur)
		}
		cur, curMax = nil, 0
	}
	setVerse := func(n int, text string) {
		if n <= 0 {
			return
		}
		for len(cur) < n {
			cur = append(cur, "") // pad gaps so verse numbers stay accurate
		}
		cur[n-1] = strings.TrimSpace(text)
		if n > curMax {
			curMax = n
		}
	}
	lastVerse := 0
	for _, line := range strings.Split(string(b), "\n") {
		if m := chapRe.FindStringSubmatch(line); m != nil {
			flush()
			cur = []string{}
			lastVerse = 0
			continue
		}
		if m := verseRe.FindStringSubmatch(line); m != nil {
			n, _ := strconv.Atoi(m[1])
			setVerse(n, m[2])
			lastVerse = n
			continue
		}
		// continuation line for the current verse (rare wrap)
		if cur != nil && lastVerse > 0 && strings.TrimSpace(line) != "" &&
			!strings.HasPrefix(line, "#") && !strings.HasPrefix(line, ">") &&
			!strings.HasPrefix(line, "---") {
			if lastVerse <= len(cur) && cur[lastVerse-1] != "" {
				cur[lastVerse-1] += " " + strings.TrimSpace(line)
			}
		}
	}
	flush()
	return chapters, nil
}

func main() {
	src := flag.String("src", ".", "path to ethiopian-complete (has canon.json + books/)")
	out := flag.String("out", "index.html", "output HTML file")
	flag.Parse()

	cb, err := os.ReadFile(filepath.Join(*src, "canon.json"))
	must(err)
	var cf canonFile
	must(json.Unmarshal(cb, &cf))

	var books []outBook
	var verseTotal int
	var missing []string
	for _, b := range cf.Books {
		p := filepath.Join(*src, "books", b.Slug+".md")
		ch, err := parseBook(p)
		if err != nil {
			missing = append(missing, b.Slug)
			continue
		}
		for _, c := range ch {
			verseTotal += len(c)
		}
		books = append(books, outBook{N: b.N, Slug: b.Slug, Title: b.Title, Section: b.Section, Chapters: ch})
	}

	data := map[string]any{
		"tradition": cf.Tradition,
		"books":     books,
	}
	dj, err := json.Marshal(data)
	must(err)

	html := strings.Replace(pageHTML, "/*__DATA__*/", string(dj), 1)
	must(os.WriteFile(*out, []byte(html), 0o644))

	fi, _ := os.Stat(*out)
	fmt.Printf("wrote %s  (%d books, %d verses, %.1f MB)\n", *out, len(books), verseTotal, float64(fi.Size())/1e6)
	if len(missing) > 0 {
		fmt.Printf("MISSING book files: %s\n", strings.Join(missing, ", "))
	}
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
