package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"sort"
	"strings"
	"time"
)

const (
	siteURL     = "https://trevornjeru.com"
	siteTitle   = "Trevor Njeru | Software engineer"
	description = "Software engineer building full stack applications and cloud infrastructure in TypeScript, Java and Go."
)

// embed skips names starting with "_" unless they are listed.
//
//go:embed content templates static static/_headers static/_redirects
var files embed.FS

// Image is a file under static/shots.
type Image struct {
	File    string `json:"file"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Alt     string `json:"alt"`
	Caption string `json:"caption"`
}

// Project is one entry in content/projects.json, joined with its GitHub metadata.
type Project struct {
	Slug    string   `json:"slug"`
	Repo    string   `json:"repo"`
	NPM     string   `json:"npm"`
	Title   string   `json:"title"`
	Summary string   `json:"summary"`
	Stack   []string `json:"stack"`
	Live    string   `json:"live"`
	Note    string   `json:"note"`
	Family  string   `json:"family"`
	Logo    *Image   `json:"logo"`
	Shots   []Image  `json:"shots"`
	Start   string   `json:"start"` // "2006-01"; overrides the repository's creation date
	End     string   `json:"end"`   // "now" for work still going

	GitHub    Repo       `json:"-"`
	Languages []Language `json:"-"`
	Timeline  Timeline   `json:"-"`
	Child     bool       `json:"-"` // listed under the previous project of the same family
}

// Language is one segment of the language bar.
type Language struct {
	Name, Color string
	Percent     float64
}

// Timeline places a project's span on an axis running from 2021 to the end of this year.
type Timeline struct {
	From, To    string
	Left, Width float64
	Ongoing     bool
	Ticks       []int
}

var languageColors = map[string]string{
	"CSS": "#663399", "Dockerfile": "#384d54", "Go": "#00add8", "HCL": "#844fba", "HTML": "#e34c26",
	"JavaScript": "#f1e05a", "Shell": "#89e051", "TypeScript": "#3178c6",
}

// languages follows GitHub's bar and groups anything under 1% as "Other".
func languages(bytes map[string]int) []Language {
	total := 0
	for _, n := range bytes {
		total += n
	}
	var out []Language
	other := 0.0
	for name, n := range bytes {
		percent := 100 * float64(n) / float64(total)
		if percent < 1 {
			other += percent
			continue
		}
		color, ok := languageColors[name]
		if !ok {
			color = "#8f8f8f"
		}
		out = append(out, Language{name, color, percent})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Percent > out[j].Percent })
	if other > 0 {
		out = append(out, Language{"Other", "#8f8f8f", other})
	}
	return out
}

func timeline(p Project, now time.Time) (Timeline, error) {
	const firstYear = 2021
	from, to := p.GitHub.Created, p.GitHub.Pushed
	if p.Start != "" {
		t, err := time.Parse("2006-01", p.Start)
		if err != nil {
			return Timeline{}, fmt.Errorf("%s: start: %w", p.Slug, err)
		}
		from = t
	}
	ongoing := p.End == "now"
	if ongoing {
		to = now
	}
	month := func(t time.Time) float64 { return float64((t.Year()-firstYear)*12 + int(t.Month()) - 1) }
	span := float64((now.Year() - firstYear + 1) * 12)
	line := Timeline{
		From:    from.Format("Jan 2006"),
		To:      to.Format("Jan 2006"),
		Left:    100 * month(from) / span,
		Width:   max(3, 100*(month(to)-month(from)+1)/span), // one month still shows as a dot
		Ongoing: ongoing,
	}
	if p.Start != "" {
		line.From = from.Format("2006")
	}
	if ongoing {
		line.To = "now"
	} else if line.From == line.To {
		line.To = ""
	}
	for y := firstYear; y <= now.Year(); y++ {
		line.Ticks = append(line.Ticks, y)
	}
	return line, nil
}

func loadProjects() ([]Project, error) {
	raw, err := files.ReadFile("content/projects.json")
	if err != nil {
		return nil, err
	}
	var projects []Project
	if err := json.Unmarshal(raw, &projects); err != nil {
		return nil, fmt.Errorf("content/projects.json: %w", err)
	}
	return projects, nil
}

func enrich(projects []Project, now time.Time) error {
	raw, err := files.ReadFile("content/github.json")
	if err != nil {
		return err
	}
	var meta metadata
	if err := json.Unmarshal(raw, &meta); err != nil {
		return fmt.Errorf("content/github.json: %w", err)
	}
	for i := range projects {
		p := &projects[i]
		repo, ok := meta.Repos[p.Repo]
		if !ok {
			return fmt.Errorf("%s: no metadata; run `go run . sync`", p.Repo)
		}
		p.GitHub, p.Languages = repo, languages(repo.Languages)
		if p.Timeline, err = timeline(*p, now); err != nil {
			return err
		}
		p.Child = i > 0 && p.Family != "" && projects[i-1].Family == p.Family
	}
	return nil
}

type page struct {
	Title, Description, Path, SiteURL string
	Year                              int
	Person                            map[string]any
	Projects, Family                  []Project
	Project                           Project
}

// render builds every file of the site, keyed by URL path. The server and the static build
// both use it.
func render(now time.Time) (map[string][]byte, error) {
	projects, err := loadProjects()
	if err != nil {
		return nil, err
	}
	if err := enrich(projects, now); err != nil {
		return nil, err
	}

	out := map[string][]byte{}
	add := func(url, tmpl string, p page) error {
		t, err := template.New("layout.html").
			Funcs(template.FuncMap{"join": strings.Join, "add": func(a, b float64) float64 { return a + b }}).
			ParseFS(files, "templates/layout.html", "templates/icons.html", "templates/parts.html", "templates/"+tmpl)
		if err != nil {
			return err
		}
		p.SiteURL, p.Year = siteURL, now.Year()
		var b bytes.Buffer
		if err := t.Execute(&b, p); err != nil {
			return err
		}
		out[url] = b.Bytes()
		return nil
	}

	person := map[string]any{
		"@context": "https://schema.org",
		"@type":    "Person",
		"name":     "Trevor Njeru",
		"url":      siteURL,
		"jobTitle": "Software Engineer",
		"sameAs":   []string{"https://github.com/trevv16", "https://www.linkedin.com/in/trevornjeru"},
	}
	if err := add("/", "home.html", page{Title: siteTitle, Description: description, Path: "/", Person: person, Projects: projects}); err != nil {
		return nil, err
	}
	locations := []string{siteURL + "/"}
	for _, p := range projects {
		url := "/projects/" + p.Slug
		data := page{Title: p.Title + " | Trevor Njeru", Description: p.Summary, Path: url, Project: p}
		for _, other := range projects {
			if p.Family != "" && other.Family == p.Family {
				data.Family = append(data.Family, other)
			}
		}
		sort.Slice(data.Family, func(i, j int) bool { return data.Family[i].GitHub.Created.Before(data.Family[j].GitHub.Created) })
		if err := add(url, "project.html", data); err != nil {
			return nil, err
		}
		locations = append(locations, siteURL+url)
	}
	if err := add("/404.html", "notfound.html", page{Title: "Not found | Trevor Njeru", Description: description}); err != nil {
		return nil, err
	}

	var sitemap strings.Builder
	sitemap.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n")
	for _, loc := range locations {
		fmt.Fprintf(&sitemap, "<url><loc>%s</loc></url>\n", loc)
	}
	sitemap.WriteString("</urlset>\n")
	out["/sitemap.xml"] = []byte(sitemap.String())
	out["/robots.txt"] = []byte("User-agent: *\nAllow: /\nSitemap: " + siteURL + "/sitemap.xml\n")

	err = fs.WalkDir(files, "static", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		body, err := files.ReadFile(path)
		out[strings.TrimPrefix(path, "static")] = body
		return err
	})
	return out, err
}
