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

	// For selected photos: the id of the original on Drive and the part of it
	// to show, as fractions of its size. No crop shows all of it.
	DriveID string
	Crop    crop
}

type crop struct{ left, top, right, bottom float64 }

// selected lists the photos picked by hand, best first, by page. The files
// live in the photos directory. New photos from Drive come after them.
var selected = map[string][]Work{
	"skhody": {
		{Src: "skhody-01.jpg", Caption: "Поворотні сходи з білими підсходинками та фігурною огорожею", DriveID: "1VVdMfmo_bLepjvLkkcizG7bFMHrmAMO3"},
		{Src: "skhody-02.jpg", Caption: "Темні поворотні сходи із заокругленою першою сходинкою", DriveID: "1Umpiqdr6NzCckzoGd-8rNqaczDVa1N5z"},
		{Src: "skhody-03.jpg", Caption: "Сходи з білими балясинами та шафкою під маршем", DriveID: "1VBHXKGvZHWSv1E-KtXgRwAFaNsu8RG-S"},
		{Src: "skhody-04.jpg", Caption: "Сходи з підсвіткою сходинок і пристінним поручнем", DriveID: "1P6UT0JDuZB7TlQRAsQ3N3bKGctwE6AbJ", Crop: crop{0, 0, 1, 0.684375}},
		{Src: "skhody-05.jpg", Caption: "Сходи з білими балясинами та коричневим поручнем", DriveID: "1VlVKAr_Ky_EH94ULSFT8bPZeVi3SFoOn", Crop: crop{0.140625, 0, 1, 0.89375}},
		{Src: "skhody-09.jpg", Caption: "Сходи з точеними балясинами та шафами під маршем", DriveID: "0BxSDKLv_aQhDLXpYS2ZjZGZEdWc"},
		{Src: "skhody-08.jpg", Caption: "Світлі поворотні сходи з поручнями з обох боків", DriveID: "0BxSDKLv_aQhDWGJSSmFrbXNpT3c"},
		{Src: "skhody-07.jpg", Caption: "Світлий поручень і балясини на майданчику сходів", DriveID: "1NSOKyFY-i3BGXSYXhmOxeKJ8enR_8HEw", Crop: crop{0, 0, 1, 0.740625}},
		{Src: "skhody-06.jpg", Caption: "Сходи з огорожею на другому поверсі, вид згори", DriveID: "1iHLtqrmiCgVrqwe5nsAHA0d_RtbeeVsA"},
	},
	"dveri": {
		{Src: "dveri-01.jpg", Caption: "Білі міжкімнатні двері з карнизом", DriveID: "17ISqvoiopefFMaXqvjTI9oRsU--1c2Wn"},
		{Src: "dveri-02.jpg", Caption: "Коричневі двері зі вставками з рельєфного скла", DriveID: "1UgwOJjtIa1ao-15qDt-I2c1co7COSce1"},
		{Src: "dveri-06.jpg", Caption: "Білі двері та сходи в одному інтер'єрі", DriveID: "1D6MrZbCdRpbEBSkSXpq8ozyVgXtgjZHs", Crop: crop{0.269333, 0, 1, 0.925}},
		{Src: "dveri-04.jpg", Caption: "Білі двері зі скляною фрамугою та карнизом", DriveID: "1ZECmv8kXB0UKOANUeSue__rfW29m-yNk", Crop: crop{0.157754, 0, 1, 1}},
		{Src: "dveri-05.jpg", Caption: "Сірі міжкімнатні двері поруч зі сходами", DriveID: "1laTyWgdzhdJaa5JBWjwsvyty4AkbvPcw", Crop: crop{0, 0, 1, 0.9625}},
		{Src: "dveri-03.jpg", Caption: "Білі двері з горизонтальними скляними вставками", DriveID: "1jX_zSepaOyQjk-dBhHsR6y4_Cg_NbPvk", Crop: crop{0.25, 0.03, 1, 0.92}},
	},
}

// hidden lists photos and whole folders on Drive that must not appear on the
// site, by id: the part of a photo's link after /d/, or of a folder's link
// after /folders/.
var hidden = map[string]string{
	"1O8nPAtzm7dvBJeVSodjpSARZzwFIyaiq": "not our work",
	"1TbhCh3AAOIkYRLOpj8d1-NvFwLUNdfWK": "catalogue picture",
	"0BxSDKLv_aQhDbEpwdVhYSlY0Y0U":      "catalogue picture",
	"1HClqxB76WZE_trbZ-0obmYGxyGQpfb8l": "origin unclear",
	"143EAuyMGVpA-nzoI8SlagSIYvvPKlpSv": "origin unclear",
	"1cHoacGyKUhB0M22dn90LdcgWYu_L3-2l": "person in the frame",
	"17Lj6PEwuu_2jdVxmS9I49BHcrvVcYVHv": "person in the frame",
	"1cgmCy7_19FanGG6D5r5OE1GR8Ijh2yeC": "close-up of a defect",
	"1Uv1RaNy9qnG8PFho-RrIrBZtYHlagsq9": "blurred or dark",
	"1UrftVSOOwAhQFAxpqw-E8gjBxPYerVpo": "blurred or dark",
	"1YNsRY666L7WPprrElgmUTr7rfVOveZ54": "blurred or dark",
	"13_RQ7x3L6RlrCOAwjxdJlCaE3kS7OJQR": "blurred or dark",
	"1gzj6NBNCmdTF--sA1HeEw9A8sSmtD7to": "blurred or dark",
	"1U_c334yxq0a3f6gnOENSOPVxCwqhXOFI": "building clutter",
	"1UpqX_W3ySIdsjyYob-bNo8sGd8W_k383": "building clutter",
	"1UYeNH3iVWOdDT0GZztVp5rdthnDiBWSZ": "building clutter",
	"1FEwzjgDaeQyOGpKiITJs7ZhFMTHpD8oC": "building clutter",
	"1tezrH83JZGSYXmz5Xr5r-oduL-Gkl2MY": "building clutter",
	"1z6dwdZMxyRfuxaN4EU-XFlRQzsdUDrLA": "building clutter",
	"1Q2xnj2VliMlCS8xs5esdlEycFZ0T1u4U": "building clutter",
	"1XqFL88hbUBBfEcxboHiiGn8DA8op1vFJ": "building clutter",
	"1OWzfWq1YBy_l-n-SdZvuXyeZ-g7JZ8_R": "building clutter",
	"1uQm1tDt6ZC33AabG9VF9uBGsOvvrnK69": "building clutter",
	"1-6NAMnFdLIk2SMkWBGm8Xg4_Ev3CSsCy": "building clutter",
	"1dxJSiLoJzo9TLlk1A9tbFuzm3EeAlbCR": "duplicate",
	"1h-D1QupdFQeMzMj2nutDAtpMMcHAEJ9B": "duplicate",
	"1n7gzTtS3jJJneuucNdZiMcw9ZQ13mWXm": "duplicate",
	"0BxSDKLv_aQhDWF9MbGtzaE56dVU":      "folder of pictures from elsewhere",
	"0BxSDKLv_aQhDU2l5TWZDUTFzc00":      "folder of pictures from elsewhere",
	"0BxSDKLv_aQhDVGNDUWRfTzNyaFE":      "folder of pictures from elsewhere",
	"0BxSDKLv_aQhDbWx4S2pLaHZkd2s":      "folder of pictures from elsewhere",
	"1fUl_8pO1vnx-HOPKfF8WUdFn15q4aAxW": "mixed folder",
	"1xqgziPpJiPWKkluIT2Mp-htY9Eq2FjOk": "mixed folder",
}

// downloaded matches the names of pictures saved from the web.
var downloaded = regexp.MustCompile(`(?i)^(getimage|download)\b`)

// selectedWork finds a selected photo by the id of its original.
func selectedWork(driveID string) (Work, bool) {
	for _, works := range selected {
		for _, w := range works {
			if w.DriveID == driveID {
				return w, true
			}
		}
	}
	return Work{}, false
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
