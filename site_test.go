package main

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestRoutes(t *testing.T) {
	site, err := render(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	h := handler(site)
	for url, want := range map[string]int{
		"/":                                    http.StatusOK,
		"/projects/tuneslap":                   http.StatusOK,
		"/projects/rental-property-calculator": http.StatusOK,
		"/projects/youtube-caption-search":     http.StatusOK,
		"/projects/h3-map-js":                  http.StatusOK,
		"/projects/next-ts-tailwind":           http.StatusOK,
		"/styles.css":                          http.StatusOK,
		"/sitemap.xml":                         http.StatusOK,
		"/projects":                            http.StatusMovedPermanently,
		"/blog":                                http.StatusNotFound,
		"/_headers":                            http.StatusNotFound,
		"/_redirects":                          http.StatusNotFound,
		"/projects/":                           http.StatusMovedPermanently,
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", url, nil))
		if rec.Code != want {
			t.Errorf("GET %s = %d, want %d", url, rec.Code, want)
		}
	}
}

// Cloudflare needs both files for headers and redirects.
func TestCloudflareFilesAreBuilt(t *testing.T) {
	site, err := render(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, url := range []string{"/_headers", "/_redirects"} {
		if len(site[url]) == 0 {
			t.Errorf("%s is missing from the build", url)
		}
	}
}

func TestInternalLinksAndAssetsResolve(t *testing.T) {
	site, err := render(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	local := regexp.MustCompile(`(?:href|src)="(/[^"]*)"`)
	for url, body := range site {
		for _, m := range local.FindAllStringSubmatch(string(body), -1) {
			if _, ok := site[m[1]]; !ok {
				t.Errorf("%s links to missing %s", url, m[1])
			}
		}
	}
	if strings.Contains(string(site["/sitemap.xml"]), "blog") {
		t.Error("sitemap lists the hidden blog")
	}
}

func TestWWWRedirectsToApex(t *testing.T) {
	rec := httptest.NewRecorder()
	handler(nil).ServeHTTP(rec, httptest.NewRequest("GET", "http://www.trevornjeru.com/a?x=1", nil))
	if got := rec.Header().Get("Location"); rec.Code != http.StatusPermanentRedirect || got != "https://trevornjeru.com/a?x=1" {
		t.Errorf("got %d %q", rec.Code, got)
	}
}

// External links open in a new tab.
func TestExternalLinksOpenInANewTab(t *testing.T) {
	site, err := render(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	outbound := regexp.MustCompile(`<a [^>]*href="https?://[^>]*>`)
	found := 0
	for url, body := range site {
		for _, tag := range outbound.FindAllString(string(body), -1) {
			found++
			if !strings.Contains(tag, `target="_blank" rel="noopener noreferrer"`) {
				t.Errorf("%s: %s", url, tag)
			}
		}
	}
	if found == 0 {
		t.Error("no outbound links found")
	}
}
