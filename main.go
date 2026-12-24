// Command trevornjeru.com serves trevornjeru.com, or writes it out as static files.
//
//	go run .          serve on :8080 (PORT overrides)
//	go run . build    write the site to ./dist
//	go run . sync     refresh content/github.json from GitHub
package main

import (
	"bytes"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	command := ""
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	if command == "sync" {
		if err := syncMetadata(); err != nil {
			log.Fatal(err)
		}
		return
	}
	site, err := render(time.Now())
	if err != nil {
		log.Fatal(err)
	}
	switch command {
	case "":
	case "build":
		if err := build(site, "dist"); err != nil {
			log.Fatal(err)
		}
		return
	default:
		log.Fatalf("unknown command %q", command)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{Addr: ":" + port, Handler: handler(site), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("listening on http://localhost:%s", port)
	log.Fatal(server.ListenAndServe())
}

// build writes each page as <path>.html, which Cloudflare serves at the extensionless URL.
func build(site map[string][]byte, dir string) error {
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	for url, body := range site {
		name := url
		switch {
		case url == "/":
			name = "/index.html"
		case strings.HasPrefix(url, "/projects/"):
			name = url + ".html"
		}
		target := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, body, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func handler(site map[string][]byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if host, ok := strings.CutPrefix(r.Host, "www."); ok {
			http.Redirect(w, r, "https://"+host+r.URL.RequestURI(), http.StatusPermanentRedirect)
			return
		}
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")

		if r.URL.Path == "/projects" || r.URL.Path == "/projects/" {
			http.Redirect(w, r, "/", http.StatusMovedPermanently)
			return
		}
		body, ok := site[r.URL.Path]
		if !ok || r.URL.Path == "/_headers" || r.URL.Path == "/_redirects" {
			h.Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write(site["/404.html"])
			return
		}
		contentType := mime.TypeByExtension(path.Ext(r.URL.Path))
		if contentType == "" {
			contentType = "text/html; charset=utf-8"
		}
		h.Set("Content-Type", contentType)
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(body))
	})
}
