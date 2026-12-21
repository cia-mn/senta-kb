package kb

import (
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSearchRanksSections(t *testing.T) {
	ix := load(fstest.MapFS{
		"content/senta/permit.md": {Data: []byte("---\ntitle: Ажлын зөвшөөрөл\nsource: Senta dev\n---\n\nТаниулга.\n\n## Ажлын зөвшөөрөл хаах (close-out)\n\nГүйцэтгэгч гарын үсэг зурна.\n\n## Зөвшөөрлийн PDF татах\n\nБатлагдсан зөвшөөрлийг PDF-ээр татна.\n")},
		"content/law/khabea.md":   {Data: []byte("---\ntitle: \"ХАБЭА-н тухай хууль\"\nsource: https://legalinfo.mn\n---\n\n## Ажил олгогчийн үүрэг\n\nАжил олгогч зааварчилгаа өгнө. Зөвшөөрөл олгоно.\n")},
		"content/news/x.md":       {Data: []byte("no frontmatter\n")},
		"content/practice/t.md":   {Data: []byte("---\ntitle: Товчлол\nsource: x\n---\n\n## Зөвшөөрөл гэж юу вэ\n\nТайлбар.\n\n## Товчлол\n\nАЭЗ: ажил эхлүүлэх зөвшөөрөл.\n")},
	})

	if got := len(ix.sections); got != 7 {
		t.Fatalf("sections = %d, want 7 (intro, 2 permit, 1 law, 1 headless news, 2 practice)", got)
	}
	hits := ix.search("зөвшөөрлийн хаах", "", 3)
	if len(hits) == 0 || hits[0].Heading != "Ажлын зөвшөөрөл хаах (close-out)" {
		t.Fatalf("top hit = %+v, want the close-out section", hits)
	}
	if hits[0].Title != "Ажлын зөвшөөрөл" || hits[0].Source != "Senta dev" || hits[0].Category != "senta" {
		t.Fatalf("frontmatter not carried: %+v", hits[0])
	}
	if hits := ix.search("PERMIT close-out", "", 1); len(hits) != 1 || !strings.Contains(hits[0].Heading, "close-out") {
		t.Fatalf("English words: %+v", hits)
	}
	if hits := ix.search("зөвшөөрөл", "law", 5); len(hits) != 1 || hits[0].Category != "law" || hits[0].Title != "ХАБЭА-н тухай хууль" {
		t.Fatalf("category filter: %+v", hits)
	}
	if hits := ix.search("АЭЗ гэж юу вэ", "", 1); len(hits) != 1 || hits[0].Heading != "Товчлол" {
		t.Fatalf("question words must not outrank the subject: %+v", hits)
	}
	if hits := ix.search("гагнуур", "", 5); len(hits) != 0 {
		t.Fatalf("no match should be empty: %+v", hits)
	}
	if news := ix.search("frontmatter", "news", 1); len(news) != 1 || news[0].Title != "x" {
		t.Fatalf("note without frontmatter: %+v", news)
	}
}

// TestContent lints the embedded notes against the format every note must
// follow (see README.md).
func TestContent(t *testing.T) {
	mixed := regexp.MustCompile(`[\p{Cyrillic}][A-Za-z]|[A-Za-z][\p{Cyrillic}]`)
	files := map[string]bool{}
	for _, s := range Sections() {
		where := s.File + " › " + s.Heading
		files[s.File] = true
		if s.Title == "" || s.Source == "" {
			t.Errorf("%s: frontmatter needs title and source", s.File)
		}
		switch s.Category {
		case "senta", "law", "standard", "practice", "news":
		default:
			t.Errorf("%s: notes go in content/<senta|law|standard|practice|news>/", s.File)
		}
		if w := mixed.FindString(s.Heading + " " + s.Text); w != "" {
			t.Errorf("%s: Latin letter inside a Cyrillic word near %q", where, w)
		}
		if n := len([]rune(s.Text)); n > 3000 {
			t.Errorf("%s: %d characters; split sections over 3000", where, n)
		}
	}
	if len(files) == 0 {
		t.Fatal("no notes embedded")
	}
}
