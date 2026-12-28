// Command dubdubom generates the static site dubdubom.com.ua.
//
//	go run . -out public            draft build, open questions are highlighted
//	go run . -out public -release   fails while any open question remains
//	go run . -out public -sync      first downloads photos from Google Drive
package main

import (
	"bytes"
	"cmp"
	"embed"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Files that start with an underscore are embedded only when named.
//
//go:embed templates static static/root/_redirects
var assets embed.FS

const (
	baseURL = "https://www.dubdubom.com.ua"
	brand   = "Дуб Дубом"
	phone   = "097 353 0191"
	tel     = "+380973530191"
	email   = "dubdubomv@gmail.com"

	// Prices confirmed on 2026-12-28. The workshop quotes a step at 192 USD;
	// converted at the National Bank rate of 44.82 and rounded.
	stepPrice = "8600 грн"
	doorPrice = "8000 грн"
)

// Page is one page of the site. Slug is empty for the home page.
type Page struct {
	Slug, Menu, Title, Description string
}

var pages = []Page{
	{"", "", "Дерев'яні сходи та двері на замовлення, Львів", "Дерев'яні сходи й двері на замовлення: міряємо, виготовляємо, фарбуємо та встановлюємо. Львів і околиці, майстерня в Пустомитах. Телефон " + phone + "."},
	{"skhody", "Сходи", "Дубові сходи на замовлення у Львові: види й монтаж", "Сходи з дуба та ясеня за вашими розмірами. З ясеня від " + stepPrice + " за сходинку з монтажем. Львів та околиці. Телефон " + phone + "."},
	{"obshyvka-betonnykh-skhodiv", "", "Обшивка бетонних сходів деревом, Львів", "Обшивка бетонних сходів деревом у Львові та околицях: вирівнювання, сходинки, бічні частини, фарбування. Телефон " + phone + "."},
	{"dveri", "Двері", "Дерев'яні двері на замовлення у Львові", "Двері з дерева та МДФ за розміром вашого отвору. Комплект з МДФ від " + doorPrice + " «під ключ». Львів та околиці. Телефон " + phone + "."},
	{"mebli", "Меблі", "Дерев'яні меблі на замовлення, Львів", "Комоди, столи та інші меблі з дерева за вашими розмірами. Майстерня в Пустомитах під Львовом. Телефон " + phone + "."},
	{"roboty", "Наші роботи", "Фото наших сходів і дверей", "Фото сходів, дверей і меблів, які ми зробили у своїй майстерні в Пустомитах під Львовом."},
	{"tsina", "Ціна", "Від чого залежить ціна дерев'яних сходів", "Що входить у ціну дерев'яних сходів: замір, деревина, виготовлення, фарбування, монтаж. І як зробити їх дешевшими."},
	{"kontakty", "Контакти", "Контакти майстерні у Пустомитах", "Телефон " + phone + ". Столярна майстерня в Пустомитах, працюємо у Львові та околицях."},
}

// Path is the address of the page on the site.
func (p Page) Path() string {
	if p.Slug == "" {
		return "/"
	}
	return "/" + p.Slug + "/"
}

type builder struct {
	release  bool
	photoDir string
	photos   []string // file names, newest first
	todos    []string
}

type view struct {
	Page
	Brand, Phone, Tel, Email, Canonical string
	StepPrice, DoorPrice                string
	Body                                template.HTML
	Pages                               []Page
	Draft                               bool
	Schema                              any
}

// todo marks a fact that the workshop has not confirmed yet.
func (b *builder) todo(q string) template.HTML {
	b.todos = append(b.todos, q)
	return template.HTML(`<mark>уточнити: ` + template.HTMLEscapeString(q) + `</mark>`)
}

func (b *builder) templates() (*template.Template, error) {
	css, err := assets.ReadFile("static/style.css")
	if err != nil {
		return nil, err
	}
	// The logo is not in the repository yet; without it the name is text.
	_, logoErr := fs.Stat(assets, "static/root/logo.webp")
	return template.New("").Funcs(template.FuncMap{
		"todo":     b.todo,
		"works":    b.works,
		"newWorks": b.newWorks,
		"hasLogo":  func() bool { return logoErr == nil },
		"home": func() []Work {
			s, d := b.works("skhody"), b.works("dveri")
			if len(s) == 0 {
				return nil
			}
			return append(s[1:min(5, len(s))], d[:min(2, len(d))]...)
		},
		"first": func(n int, w []Work) []Work {
			return w[:min(n, len(w))]
		},
		"css": func() template.CSS { return template.CSS(css) },
	}).ParseFS(assets, "templates/*.html")
}

// page renders the named template inside the layout.
func (b *builder) page(t *template.Template, p Page, name string, draft bool) ([]byte, error) {
	v := view{
		Page: p, Brand: brand, Phone: phone, Tel: tel, Email: email,
		StepPrice: stepPrice, DoorPrice: doorPrice,
		Canonical: baseURL + p.Path(), Pages: pages, Draft: draft,
		Schema: map[string]any{
			"@context": "https://schema.org", "@type": "HomeAndConstructionBusiness",
			"name": brand, "url": baseURL + "/", "telephone": tel, "email": email,
			"address": map[string]string{
				"@type": "PostalAddress", "addressLocality": "Пустомити",
				"addressRegion": "Львівська область", "addressCountry": "UA",
			},
			"areaServed": []string{"Львів", "Пустомити", "Львівська область"},
		},
	}
	var body, out bytes.Buffer
	if err := t.ExecuteTemplate(&body, name, v); err != nil {
		return nil, err
	}
	v.Body = template.HTML(body.String())
	err := t.ExecuteTemplate(&out, "layout", v)
	return out.Bytes(), err
}

// site renders every page and returns the files to publish by path.
func (b *builder) site() (map[string][]byte, error) {
	files := map[string][]byte{}
	photos, err := filepath.Glob(filepath.Join(b.photoDir, "*.jpg"))
	if err != nil {
		return nil, err
	}
	slices.Reverse(photos) // names start with a date
	for _, path := range photos {
		name := filepath.Base(path)
		b.photos = append(b.photos, name)
		if files["photos/"+name], err = os.ReadFile(path); err != nil {
			return nil, err
		}
	}
	t, err := b.templates()
	if err != nil {
		return nil, err
	}
	for _, p := range pages {
		if files[filepath.Join(p.Slug, "index.html")], err = b.page(t, p, cmp.Or(p.Slug, "home"), !b.release); err != nil {
			return nil, err
		}
	}
	// Cloudflare answers unknown addresses with this page.
	if files["404.html"], err = b.page(t, Page{Title: "Сторінку не знайдено"}, "notfound", true); err != nil {
		return nil, err
	}
	if b.release && len(b.todos) > 0 {
		return nil, fmt.Errorf("%d open questions remain:\n- %s", len(b.todos), strings.Join(b.todos, "\n- "))
	}
	files["sitemap.xml"] = sitemap()
	files["robots.txt"], files["_headers"] = indexing(b.release)

	const root = "static/root" // copied to the top of the site
	entries, err := assets.ReadDir(root)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if files[e.Name()], err = assets.ReadFile(root + "/" + e.Name()); err != nil {
			return nil, err
		}
	}
	return files, nil
}

// indexing returns robots.txt and the Cloudflare headers that keep drafts, and
// always the technical workers.dev address, out of search results.
func indexing(release bool) (robots, headers []byte) {
	if !release {
		return []byte("User-agent: *\nDisallow: /\n"), []byte("/*\n  X-Robots-Tag: noindex\n")
	}
	return []byte("User-agent: *\nAllow: /\nSitemap: " + baseURL + "/sitemap.xml\n"),
		[]byte("https://:worker.:account.workers.dev/*\n  X-Robots-Tag: noindex\n")
}

func sitemap() []byte {
	var buf bytes.Buffer
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">` + "\n")
	for _, p := range pages {
		fmt.Fprintf(&buf, "  <url><loc>%s</loc></url>\n", baseURL+p.Path())
	}
	buf.WriteString("</urlset>\n")
	return buf.Bytes()
}

func run() error {
	out := flag.String("out", "public", "output directory")
	sync := flag.Bool("sync", false, "download photos from Google Drive, needs GOOGLE_API_KEY")
	release := flag.Bool("release", false, "fail while open questions remain and allow indexing")
	flag.Parse()

	const photoDir = "photos"
	if *sync {
		if err := syncPhotos(photoDir); err != nil {
			return err
		}
	}
	b := &builder{release: *release, photoDir: photoDir}
	files, err := b.site()
	if err != nil {
		return err
	}
	for name, data := range files {
		path := filepath.Join(*out, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return err
		}
	}
	log.Printf("%d pages, %d photos, %d open questions", len(pages), len(b.photos), len(b.todos))
	return nil
}

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
