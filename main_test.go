package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestSite(t *testing.T) {
	files, err := (&builder{used: map[string]bool{}}).site()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]string{}
	href := regexp.MustCompile(`href="(/[^"]*)"`)
	for name, data := range files {
		if !strings.HasSuffix(name, ".html") {
			continue
		}
		html := string(data)
		title := regexp.MustCompile(`<title>(.*?)</title>`).FindString(html)
		if other, dup := seen[title]; dup || title == "" {
			t.Errorf("%s: title %q is empty or repeats %s", name, title, other)
		}
		seen[title] = name
		if n := strings.Count(html, "<h1"); n != 1 {
			t.Errorf("%s: %d h1 elements", name, n)
		}
		for _, m := range href.FindAllStringSubmatch(html, -1) {
			target := strings.TrimPrefix(m[1], "/")
			if target == "" || strings.HasSuffix(target, "/") {
				target += "index.html"
			}
			if _, ok := files[target]; !ok {
				t.Errorf("%s: broken link %s", name, m[1])
			}
		}
		if !strings.Contains(html, `<link rel="icon" href="/favicon.ico"`) {
			t.Errorf("%s: no icon", name)
		}
		if !strings.Contains(html, `"telephone":"+380973530191"`) && !strings.Contains(html, `"telephone":"\u002b380973530191"`) {
			t.Errorf("%s: no business data", name)
		}
	}
}

func TestReleaseRefusesOpenQuestions(t *testing.T) {
	if _, err := (&builder{release: true, used: map[string]bool{}}).site(); err == nil {
		t.Fatal("release build passed with open questions")
	}
}

func TestLogoFallsBackToText(t *testing.T) {
	dir := t.TempDir()
	home := func() string {
		files, err := (&builder{photoDir: dir, used: map[string]bool{}}).site()
		if err != nil {
			t.Fatal(err)
		}
		return string(files["index.html"])
	}
	const img = `<img src="/photos/logo.webp"`
	if html := home(); strings.Contains(html, img) || !strings.Contains(html, `<a class="logo" href="/">`+brand+`</a>`) {
		t.Error("no text name without the logo file")
	}
	if err := os.WriteFile(filepath.Join(dir, "logo.webp"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(home(), img) {
		t.Error("logo file is not used")
	}
}

func TestIndexing(t *testing.T) {
	if got := string(headerRules(false)); !strings.HasPrefix(got, "/*\n") {
		t.Errorf("draft headers = %q", got)
	}
	if got := string(headerRules(true)); strings.HasPrefix(got, "/*") || !strings.Contains(got, "workers.dev/*\n") {
		t.Errorf("release headers = %q", got)
	}
}
