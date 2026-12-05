// Package web holds the portal's pages (German texts): one template file, the style inlined so a page
// is a single request.
package web

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"strings"
	"time"
)

//go:embed pages.html style.css
var files embed.FS

var months = []string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"}

var berlin = func() *time.Location {
	if l, err := time.LoadLocation("Europe/Berlin"); err == nil {
		return l
	}
	return time.Local
}()

var funcs = template.FuncMap{
	// two values for a sub-template: the page's data and one app ({{template "install" (pair $ .)}})
	"pair": func(page, app any) map[string]any { return map[string]any{"Page": page, "App": app} },
	// 5. Dezember 2027
	"date": func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		t = t.In(berlin)
		return fmt.Sprintf("%d. %s %d", t.Day(), months[t.Month()-1], t.Year())
	},
	"datetime": func(t time.Time) string {
		if t.IsZero() {
			return ""
		}
		t = t.In(berlin)
		return fmt.Sprintf("%d. %s %d, %02d:%02d", t.Day(), months[t.Month()-1], t.Year(), t.Hour(), t.Minute())
	},
	// days from now, for "läuft in 12 Tagen ab"
	"days": func(t time.Time) int { return int(time.Until(t).Hours() / 24) },
	"mb":   func(n int64) string { return strings.Replace(fmt.Sprintf("%.1f MB", float64(n)/1e6), ".", ",", 1) },
	"join": func(s []string) string {
		switch len(s) {
		case 0:
			return ""
		case 1:
			return s[0]
		}
		return strings.Join(s[:len(s)-1], ", ") + " und " + s[len(s)-1]
	},
	"short": func(udid string) string {
		if len(udid) > 12 {
			return "…" + udid[len(udid)-8:]
		}
		return udid
	},
	"deref": func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	},
	"class": func(c string) string {
		switch c {
		case "IPAD":
			return "iPad"
		case "IPHONE":
			return "iPhone"
		case "IPOD":
			return "iPod"
		}
		return c
	},
	"css": func() template.CSS {
		b, _ := files.ReadFile("style.css")
		return template.CSS(b)
	},
}

var pages = template.Must(template.New("").Funcs(funcs).ParseFS(files, "pages.html"))

// Render writes a page ("catalog", "app", "refused", "waiting").
func Render(w io.Writer, page string, data any) error {
	return pages.ExecuteTemplate(w, page, data)
}
