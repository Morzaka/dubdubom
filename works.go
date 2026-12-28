package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

// Work is one photo of finished work.
type Work struct {
	Src, Caption string
	DriveID      string // of the original, for selected photos
}

// selected lists the photos picked by hand, best first, by page. The files
// live in the photos directory. New photos from Drive come after them.
var selected = map[string][]Work{
	"skhody": {
		{Src: "skhody-01.jpg", Caption: "Поворотні сходи з білими підсходинками та фігурною огорожею", DriveID: "1VVdMfmo_bLepjvLkkcizG7bFMHrmAMO3"},
		{Src: "skhody-02.jpg", Caption: "Темні поворотні сходи із заокругленою першою сходинкою", DriveID: "1Umpiqdr6NzCckzoGd-8rNqaczDVa1N5z"},
		{Src: "skhody-03.jpg", Caption: "Сходи з білими балясинами та шафкою під маршем", DriveID: "1VBHXKGvZHWSv1E-KtXgRwAFaNsu8RG-S"},
		{Src: "skhody-04.jpg", Caption: "Сходи з підсвіткою сходинок і пристінним поручнем", DriveID: "1P6UT0JDuZB7TlQRAsQ3N3bKGctwE6AbJ"},
		{Src: "skhody-05.jpg", Caption: "Сходи з білими балясинами та коричневим поручнем", DriveID: "1VlVKAr_Ky_EH94ULSFT8bPZeVi3SFoOn"},
		{Src: "skhody-09.jpg", Caption: "Сходи з точеними балясинами та шафами під маршем", DriveID: "0BxSDKLv_aQhDLXpYS2ZjZGZEdWc"},
		{Src: "skhody-08.jpg", Caption: "Світлі поворотні сходи з поручнями з обох боків", DriveID: "0BxSDKLv_aQhDWGJSSmFrbXNpT3c"},
		{Src: "skhody-07.jpg", Caption: "Світлий поручень і балясини на майданчику сходів", DriveID: "1NSOKyFY-i3BGXSYXhmOxeKJ8enR_8HEw"},
		{Src: "skhody-06.jpg", Caption: "Сходи з огорожею на другому поверсі, вид згори", DriveID: "1iHLtqrmiCgVrqwe5nsAHA0d_RtbeeVsA"},
	},
	"dveri": {
		{Src: "dveri-01.jpg", Caption: "Білі міжкімнатні двері з карнизом", DriveID: "17ISqvoiopefFMaXqvjTI9oRsU--1c2Wn"},
		{Src: "dveri-02.jpg", Caption: "Коричневі двері зі вставками з рельєфного скла", DriveID: "1UgwOJjtIa1ao-15qDt-I2c1co7COSce1"},
		{Src: "dveri-06.jpg", Caption: "Білі двері та сходи в одному інтер'єрі", DriveID: "1D6MrZbCdRpbEBSkSXpq8ozyVgXtgjZHs"},
		{Src: "dveri-04.jpg", Caption: "Білі двері зі скляною фрамугою та карнизом", DriveID: "1ZECmv8kXB0UKOANUeSue__rfW29m-yNk"},
		{Src: "dveri-05.jpg", Caption: "Сірі міжкімнатні двері поруч зі сходами", DriveID: "1laTyWgdzhdJaa5JBWjwsvyty4AkbvPcw"},
		{Src: "dveri-03.jpg", Caption: "Білі двері з горизонтальними скляними вставками", DriveID: "1jX_zSepaOyQjk-dBhHsR6y4_Cg_NbPvk"},
	},
}

// hidden lists photos in the Drive folder that must not appear on the site, by
// file id: the part of a photo's link after /d/.
var hidden = map[string]string{
	"1O8nPAtzm7dvBJeVSodjpSARZzwFIyaiq": "not our work",
	"1cgmCy7_19FanGG6D5r5OE1GR8Ijh2yeC": "close-up of a defect",
}

// downloaded matches the names of pictures saved from the web.
var downloaded = regexp.MustCompile(`(?i)^(getimage|download)\b`)

// selectedFile returns the name under which a selected photo is saved, or ""
// for other photos.
func selectedFile(driveID string) string {
	for _, works := range selected {
		for _, w := range works {
			if w.DriveID == driveID {
				return w.Src
			}
		}
	}
	return ""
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
				works = append(works, Work{Src: b.photoURL(name), Caption: w.Caption})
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
		works = append(works, Work{Src: b.photoURL(driveDir + "/" + name), Caption: "Робота майстерні " + brand})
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
