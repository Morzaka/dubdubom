// Command dubdubom generates the static site dubdubom.com.ua.
//
//	go run . -out public            draft build, open questions are highlighted
//	go run . -out public -release   fails while any open question remains
//	go run . -preview preview.html  all pages in one file, for review
//	go run . -sync                  first download photos from Google Drive
package main

import (
	"bytes"
	"embed"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

//go:embed templates static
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

// redirects maps the paths of the old Google Sites pages to the new ones.
var redirects = [][2]string{
	{"/головна", "/"},
	{"/фото", "/roboty/"},
	{"/статті", "/tsina/"},
	{"/контакти", "/kontakty/"},
}

func (p Page) path() string {
	if p.Slug == "" {
		return "/"
	}
	return "/" + p.Slug + "/"
}

func (p Page) templateName() string {
	if p.Slug == "" {
		return "home"
	}
	return p.Slug
}

type builder struct {
	preview, release bool
	photoDir         string
	used             map[string]bool // photos to publish
	todos            []string
}

type view struct {
	Page
	Brand, Phone, Tel, Email, Canonical string
	StepPrice, DoorPrice                string
	Body                                template.HTML
	Pages                               []Page
	Preview, Draft                      bool
	Schema                              any
}

func (b *builder) link(slug string) (template.URL, error) {
	i := slices.IndexFunc(pages, func(p Page) bool { return p.Slug == slug })
	if i < 0 {
		return "", fmt.Errorf("link to unknown page %q", slug)
	}
	if b.preview {
		return template.URL("#" + pages[i].templateName()), nil
	}
	return template.URL(pages[i].path()), nil
}

// todo marks a fact that the workshop has not confirmed yet.
func (b *builder) todo(q string) template.HTML {
	b.todos = append(b.todos, q)
	return template.HTML(`<mark>уточнити: ` + template.HTMLEscapeString(q) + `</mark>`)
}

func (b *builder) view(p Page) view {
	return view{
		Page: p, Brand: brand, Phone: phone, Tel: tel, Email: email,
		StepPrice: stepPrice, DoorPrice: doorPrice,
		Canonical: baseURL + p.path(), Pages: pages,
		Preview: b.preview, Draft: !b.release,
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
}

func (b *builder) templates() (*template.Template, error) {
	css, err := assets.ReadFile("static/style.css")
	if err != nil {
		return nil, err
	}
	return template.New("").Funcs(template.FuncMap{
		"link":   b.link,
		"todo":   b.todo,
		"stairs": stairsSVG,
		"works":  b.works,
		"logo":   b.logo,
		"home": func() []Work {
			s, d := b.works("skhody"), b.works("dveri")
			if len(s) == 0 {
				return nil
			}
			return append(s[1:min(5, len(s))], d[:min(2, len(d))]...)
		},
		"drive": b.fromDrive,
		"first": func(n int, w []Work) []Work {
			return w[:min(n, len(w))]
		},
		"css": func() template.CSS { return template.CSS(css) },
	}).ParseFS(assets, "templates/*.html")
}

func render(t *template.Template, name string, data any) ([]byte, error) {
	var buf bytes.Buffer
	err := t.ExecuteTemplate(&buf, name, data)
	return buf.Bytes(), err
}

// site renders every page and returns the files to publish by path.
func (b *builder) site() (map[string][]byte, error) {
	t, err := b.templates()
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{}
	for _, p := range pages {
		v := b.view(p)
		body, err := render(t, p.templateName(), v)
		if err != nil {
			return nil, err
		}
		v.Body = template.HTML(body)
		if files[filepath.Join(p.Slug, "index.html")], err = render(t, "layout", v); err != nil {
			return nil, err
		}
	}
	if files["404.html"], err = b.notFound(t); err != nil {
		return nil, err
	}
	if b.release && len(b.todos) > 0 {
		return nil, fmt.Errorf("%d open questions remain:\n- %s", len(b.todos), strings.Join(b.todos, "\n- "))
	}
	files["sitemap.xml"], err = sitemap()
	files["_redirects"] = redirectRules()
	files["_headers"] = headerRules(b.release)
	robots := "User-agent: *\nAllow: /\nSitemap: " + baseURL + "/sitemap.xml\n"
	if !b.release {
		robots = "User-agent: *\nDisallow: /\n"
	}
	files["robots.txt"] = []byte(robots)
	if err != nil {
		return nil, err
	}
	return files, addRootFiles(files)
}

// addRootFiles copies static/root (the site icons) to the top of the site.
func addRootFiles(files map[string][]byte) error {
	const dir = "static/root"
	entries, err := assets.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if files[e.Name()], err = assets.ReadFile(dir + "/" + e.Name()); err != nil {
			return err
		}
	}
	return nil
}

// notFound renders the page that Cloudflare answers unknown addresses with.
func (b *builder) notFound(t *template.Template) ([]byte, error) {
	v := b.view(Page{Title: "Сторінку не знайдено"})
	v.Draft = true // noindex
	body, err := render(t, "notfound", v)
	if err != nil {
		return nil, err
	}
	v.Body = template.HTML(body)
	return render(t, "layout", v)
}

// headerRules keeps drafts, and always the technical workers.dev address, out
// of search results.
func headerRules(release bool) []byte {
	rules := "https://:worker.:account.workers.dev/*\n  X-Robots-Tag: noindex\n"
	if !release {
		rules = "/*\n  X-Robots-Tag: noindex\n"
	}
	return []byte(rules)
}

// previewPage renders all pages into one document that switches on the hash.
func (b *builder) previewPage() ([]byte, error) {
	t, err := b.templates()
	if err != nil {
		return nil, err
	}
	var body bytes.Buffer
	for _, p := range pages {
		html, err := render(t, p.templateName(), b.view(p))
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&body, "<div class=\"page\" id=\"p-%s\">%s</div>\n", p.templateName(), html)
	}
	v := b.view(pages[0])
	v.Body = template.HTML(body.String())
	return render(t, "layout", v)
}

func sitemap() ([]byte, error) {
	type u struct {
		Loc string `xml:"loc"`
	}
	set := struct {
		XMLName xml.Name `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
		URLs    []u      `xml:"url"`
	}{}
	for _, p := range pages {
		set.URLs = append(set.URLs, u{baseURL + p.path()})
	}
	out, err := xml.MarshalIndent(set, "", "  ")
	return append([]byte(xml.Header), out...), err
}

func redirectRules() []byte {
	var buf bytes.Buffer
	for _, r := range redirects {
		escaped := (&url.URL{Path: r[0]}).EscapedPath()
		for _, from := range []string{r[0], r[0] + "/", escaped, escaped + "/"} {
			fmt.Fprintf(&buf, "%s %s 301\n", from, r[1])
		}
	}
	return buf.Bytes()
}

// photoNames lists the photos in dir, newest first: names start with a date.
func photoNames(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		switch strings.ToLower(filepath.Ext(e.Name())) {
		case ".jpg", ".jpeg", ".png", ".webp":
			names = append(names, e.Name())
		}
	}
	slices.Sort(names)
	slices.Reverse(names)
	return names, nil
}

func write(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func run() error {
	out := flag.String("out", "public", "output directory")
	photoDir := flag.String("photos", "photos", "directory with photos of finished work")
	sync := flag.Bool("sync", false, "download the newest photos from Google Drive, needs GOOGLE_API_KEY")
	limit := flag.Int("limit", 25, "how many of the newest photos -sync downloads besides the selected ones")
	release := flag.Bool("release", false, "fail while open questions remain and allow indexing")
	preview := flag.String("preview", "", "write all pages to this single file instead")
	flag.Parse()

	if *sync {
		if err := syncPhotos(filepath.Join(*photoDir, driveDir), *limit, log.Printf); err != nil {
			return err
		}
	}
	b := &builder{preview: *preview != "", release: *release, photoDir: *photoDir, used: map[string]bool{}}
	if b.preview {
		page, err := b.previewPage()
		if err != nil {
			return err
		}
		return write(*preview, page)
	}
	files, err := b.site()
	if err != nil {
		return err
	}
	for name, data := range files {
		if err := write(filepath.Join(*out, name), data); err != nil {
			return err
		}
	}
	for name := range b.used {
		data, err := os.ReadFile(filepath.Join(*photoDir, name))
		if err != nil {
			return err
		}
		if err := write(filepath.Join(*out, "photos", name), data); err != nil {
			return err
		}
	}
	log.Printf("%d pages, %d photos, %d open questions", len(pages), len(b.used), len(b.todos))
	return nil
}

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
