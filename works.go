package main

import (
	"os"
	"path/filepath"
	"slices"
)

// Work is one photo of finished work.
type Work struct {
	Src, Caption string
}

// selected lists the photos picked by hand, best first, by page. The files
// live in the photos directory. New photos from Drive come after them.
var selected = map[string][]Work{
	"skhody": {
		{"skhody-01.jpg", "Поворотні сходи з білими підсходинками та фігурною огорожею"},
		{"skhody-02.jpg", "Темні поворотні сходи із заокругленою першою сходинкою"},
		{"skhody-03.jpg", "Сходи з білими балясинами та шафкою під маршем"},
		{"skhody-04.jpg", "Сходи з підсвіткою сходинок і пристінним поручнем"},
		{"skhody-05.jpg", "Сходи з білими балясинами та коричневим поручнем"},
		{"skhody-09.jpg", "Сходи з точеними балясинами та шафами під маршем"},
		{"skhody-08.jpg", "Світлі поворотні сходи з поручнями з обох боків"},
		{"skhody-07.jpg", "Світлий поручень і балясини на майданчику сходів"},
		{"skhody-06.jpg", "Сходи з огорожею на другому поверсі, вид згори"},
	},
	"dveri": {
		{"dveri-01.jpg", "Білі міжкімнатні двері з карнизом"},
		{"dveri-02.jpg", "Коричневі двері зі вставками з рельєфного скла"},
		{"dveri-06.jpg", "Білі двері та сходи в одному інтер'єрі"},
		{"dveri-04.jpg", "Білі двері зі скляною фрамугою та карнизом"},
		{"dveri-05.jpg", "Сірі міжкімнатні двері поруч зі сходами"},
		{"dveri-03.jpg", "Білі двері з горизонтальними скляними вставками"},
	},
}

func isSelected(name string) bool {
	for _, works := range selected {
		if slices.ContainsFunc(works, func(w Work) bool { return w.Src == name }) {
			return true
		}
	}
	return false
}

// works returns the selected photos of a page that are present in the photos
// directory, put there by hand or by -sync.
func (b *builder) works(slug string) []Work {
	var works []Work
	for _, w := range selected[slug] {
		for _, name := range []string{w.Src, driveDir + "/" + w.Src} {
			if _, err := os.Stat(filepath.Join(b.photoDir, name)); err == nil {
				b.used[name] = true
				works = append(works, Work{b.photoURL(name), w.Caption})
				break
			}
		}
	}
	return works
}

// fromDrive returns the other photos that -sync downloaded, newest first.
func (b *builder) fromDrive() ([]Work, error) {
	names, err := photoNames(filepath.Join(b.photoDir, driveDir))
	var works []Work
	for _, name := range names {
		if isSelected(name) {
			continue // shown with its caption by works
		}
		b.used[driveDir+"/"+name] = true
		works = append(works, Work{b.photoURL(driveDir + "/" + name), "Робота майстерні " + brand})
	}
	return works, err
}

// logo returns the header picture, or "" to show the name as text: the file
// is not in the repository.
func (b *builder) logo() string {
	const name = "logo.webp"
	if _, err := os.Stat(filepath.Join(b.photoDir, name)); err != nil {
		return ""
	}
	b.used[name] = true
	return b.photoURL(name)
}

func (b *builder) photoURL(name string) string {
	if b.preview {
		return "photos/" + name
	}
	return "/photos/" + name
}
