// Package kb is Senta AI's built-in knowledge base: Markdown notes on using
// Senta, Mongolian HSE law and standards, document practice and ХАБЭА news,
// embedded in the binary and searched by keyword.
//
// Notes live in content/<category>/<slug>.md with a frontmatter (title,
// category, source, updated). Each "## " section is one search result, so a
// section has to make sense on its own.
package kb

import (
	"cmp"
	"embed"
	"io/fs"
	"math"
	"path"
	"slices"
	"strings"
	"unicode"
)

//go:embed content
var content embed.FS

// Section is one "## " section of a note, the unit Search returns. The text
// before a note's first "## " is a section headed by the note's title.
type Section struct {
	Category string // folder under content/: senta, law, standard, practice, news
	File     string // path under content/
	Title    string // the note's frontmatter title
	Source   string // the note's frontmatter source: URLs or code revisions
	Heading  string
	Text     string
	terms    map[string]int  // stem -> count in heading and text
	head     map[string]bool // stems of the heading and title
}

type index struct {
	sections []Section
	df       map[string]int // stem -> number of sections containing it
}

var defaultIndex = load(content)

// Search returns up to n sections ranked by the query's words they contain:
// rarer words count more, and a word in the heading or title counts triple.
// category limits the search to one folder; "" searches all of them.
func Search(query, category string, n int) []Section {
	return defaultIndex.search(query, category, n)
}

// Sections returns every section, for tests that lint the content.
func Sections() []Section { return defaultIndex.sections }

// Document summarizes one knowledge-base file (law, standard, practice guide, or Senta guide).
type Document struct {
	Slug     string   `json:"slug"`
	Category string   `json:"category"`
	Title    string   `json:"title"`
	Source   string   `json:"source,omitempty"`
	Headings []string `json:"headings"`
}

// Documents lists all embedded knowledge-base documents, optionally filtered by category
// (standard, law, practice, senta, news).
func Documents(category string) []Document {
	cat := strings.ToLower(strings.TrimSpace(category))
	bySlug := map[string]int{}
	var out []Document
	for _, s := range defaultIndex.sections {
		if cat != "" && s.Category != cat {
			continue
		}
		slug := strings.TrimSuffix(s.File, ".md")
		idx, exists := bySlug[slug]
		if !exists {
			bySlug[slug] = len(out)
			out = append(out, Document{
				Slug:     slug,
				Category: s.Category,
				Title:    s.Title,
				Source:   s.Source,
				Headings: []string{s.Heading},
			})
		} else {
			out[idx].Headings = append(out[idx].Headings, s.Heading)
		}
	}
	return out
}

// GetDocument returns the metadata and full Markdown text of one knowledge-base document by slug
// (e.g. "standard/mns-4969-2000" or "mns-4969-2000").
func GetDocument(slug string) (Document, string, bool) {
	want := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(slug), ".md"))
	if want == "" {
		return Document{}, "", false
	}
	var doc Document
	var b strings.Builder
	found := false
	for _, s := range defaultIndex.sections {
		cur := strings.ToLower(strings.TrimSuffix(s.File, ".md"))
		base := strings.ToLower(strings.TrimSuffix(path.Base(s.File), ".md"))
		if cur != want && base != want {
			continue
		}
		if !found {
			found = true
			doc = Document{
				Slug:     strings.TrimSuffix(s.File, ".md"),
				Category: s.Category,
				Title:    s.Title,
				Source:   s.Source,
			}
			b.WriteString("# ")
			b.WriteString(s.Title)
			b.WriteString("\n")
			if s.Source != "" {
				b.WriteString("Source: ")
				b.WriteString(s.Source)
				b.WriteString("\n")
			}
		}
		doc.Headings = append(doc.Headings, s.Heading)
		b.WriteString("\n## ")
		b.WriteString(s.Heading)
		b.WriteString("\n\n")
		b.WriteString(s.Text)
		b.WriteString("\n")
	}
	if !found {
		return Document{}, "", false
	}
	return doc, strings.TrimSpace(b.String()), true
}

func load(fsys fs.FS) *index {
	ix := &index{df: map[string]int{}}
	// Errors only come from a broken embed, which the content test catches.
	_ = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Ext(p) != ".md" {
			return err
		}
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		ix.sections = append(ix.sections, parse(strings.TrimPrefix(p, "content/"), string(data))...)
		return nil
	})
	for _, s := range ix.sections {
		for t := range s.terms {
			ix.df[t]++
		}
	}
	return ix
}

// parse splits one note into sections. It is lenient: a note without a
// frontmatter is titled by its file name.
func parse(file, src string) []Section {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	meta := map[string]string{}
	if rest, ok := strings.CutPrefix(src, "---\n"); ok {
		if fm, body, ok := strings.Cut(rest, "\n---\n"); ok {
			for _, line := range strings.Split(fm, "\n") {
				if k, v, ok := strings.Cut(line, ":"); ok {
					v = strings.TrimSpace(v)
					if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
						v = v[1 : len(v)-1]
					}
					meta[strings.TrimSpace(k)] = v
				}
			}
			src = body
		}
	}
	base := Section{Category: strings.Split(file, "/")[0], File: file, Title: meta["title"], Source: meta["source"]}
	if base.Title == "" {
		base.Title = strings.TrimSuffix(path.Base(file), ".md")
	}

	var out []Section
	heading, buf := base.Title, []string{}
	flush := func() {
		if text := strings.TrimSpace(strings.Join(buf, "\n")); text != "" {
			s := base
			s.Heading, s.Text = heading, text
			s.terms, s.head = map[string]int{}, map[string]bool{}
			for _, t := range stems(heading + "\n" + text) {
				s.terms[t]++
			}
			for _, t := range stems(heading + "\n" + base.Title) {
				s.head[t] = true
			}
			out = append(out, s)
		}
		buf = buf[:0]
	}
	for _, line := range strings.Split(src, "\n") {
		if h, ok := strings.CutPrefix(line, "## "); ok {
			flush()
			heading = strings.TrimSpace(h)
			continue
		}
		if strings.HasPrefix(line, "# ") { // the title again
			continue
		}
		buf = append(buf, line)
	}
	flush()
	return out
}

func (ix *index) search(query, category string, n int) []Section {
	q := map[string]bool{}
	for _, t := range stems(query) {
		q[t] = true
	}
	type hit struct {
		s     Section
		score float64
	}
	var hits []hit
	total := float64(len(ix.sections))
	for _, s := range ix.sections {
		if category != "" && s.Category != category {
			continue
		}
		var score float64
		for t := range q {
			tf := s.terms[t]
			if tf == 0 {
				continue
			}
			w := min(float64(tf), 3)
			if s.head[t] {
				w += 2
			}
			score += w * math.Log(1+total/float64(ix.df[t]))
		}
		if score > 0 {
			hits = append(hits, hit{s, score})
		}
	}
	slices.SortStableFunc(hits, func(a, b hit) int { return cmp.Compare(b.score, a.score) })
	out := make([]Section, 0, min(n, len(hits)))
	for _, h := range hits[:min(n, len(hits))] {
		out = append(out, h.s)
	}
	return out
}

// stems lowercases s, splits it into words and cuts each word to its first
// five letters, a crude stand-in for Mongolian stemming: зөвшөөрөл,
// зөвшөөрлийн and зөвшөөрөгч all become "зөвшө", permit and permits "permi".
//
// ponytail: prefix stemming misses stem changes (ажил/ажлын, хаах/хаасан) and
// joins unrelated words sharing a prefix. The tool description asks the model
// for base forms and English terms to make up for it; use a Mongolian stemmer
// or embeddings if search quality becomes the complaint.
func stems(s string) []string {
	words := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	out := words[:0]
	for _, w := range words {
		r := []rune(w)
		if len(r) < 2 || stopwords[w] {
			continue
		}
		out = append(out, string(r[:min(len(r), 5)]))
	}
	return out
}

// stopwords are question and filler words that would otherwise outrank the
// subject: «АЭЗ гэж юу вэ» has to find АЭЗ, not every heading ending in «гэж юу вэ».
var stopwords = map[string]bool{}

func init() {
	for _, w := range strings.Fields("гэж юу вэ бэ уу үү юм нь ба бол болон хэрхэн яаж ямар хэд хэдэн энэ тэр би бид та " +
		"the and what how is are of to in for do does can") {
		stopwords[w] = true
	}
}
