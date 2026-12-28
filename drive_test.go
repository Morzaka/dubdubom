package main

import (
	"encoding/json"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const hiddenID = "1cgmCy7_19FanGG6D5r5OE1GR8Ijh2yeC"

// fakeDrive serves two pages of the workshop's folder and one subfolder.
func fakeDrive(t *testing.T) *drive {
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	photo := func(id string, d int) driveFile {
		return driveFile{ID: id, Name: id, MimeType: "image/heic", CreatedTime: day(d), ThumbnailLink: srv.URL + "/thumb/" + id + "=s220"}
	}
	mux.HandleFunc("/files", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Goog-Api-Key") != "secret" || strings.Contains(r.URL.RawQuery, "secret") {
			http.Error(w, "bad key", http.StatusForbidden)
			return
		}
		q, keys := r.FormValue("q"), r.Header.Get("X-Goog-Drive-Resource-Keys")
		page := map[string]any{}
		switch {
		case strings.HasPrefix(q, "'"+driveFolder+"' in parents") && keys == driveFolder+"/"+driveResourceKey && r.FormValue("pageToken") == "":
			page["nextPageToken"] = "2"
			page["files"] = []driveFile{photo("old", 1), photo(hiddenID, 27), {ID: "0BxSDKLv_aQhDU2l5TWZDUTFzc00", Name: "нет", MimeType: folderType}, {ID: "sub", Name: "Сходи", MimeType: folderType, ResourceKey: "k"}}
		case strings.HasPrefix(q, "'"+driveFolder+"' in parents") && r.FormValue("pageToken") == "2":
			web := photo("web", 26)
			web.Name = "getImage (3).jpg"
			page["files"] = []driveFile{photo("new", 20), {ID: "nothumb", MimeType: "image/png", CreatedTime: day(21)}, photo("../evil", 22), web}
		case strings.HasPrefix(q, "'sub' in parents") && keys == "sub/k":
			page["files"] = []driveFile{photo("mid", 10), photo(selected["skhody"][0].DriveID, 0)}
		default:
			http.Error(w, "unexpected "+q, http.StatusBadRequest)
			return
		}
		json.NewEncoder(w).Encode(page)
	})
	mux.HandleFunc("/thumb/", func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "=s1600") || r.Header.Get("X-Goog-Api-Key") != "" {
			http.Error(w, "bad thumbnail request", http.StatusBadRequest)
			return
		}
		jpeg.Encode(w, image.NewGray(image.Rect(0, 0, 8, 6)), nil)
	})
	return newDrive(srv.URL+"/files", "secret")
}

func TestSync(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "drive")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "removed-in-drive.jpg"), nil, 0o644)

	if err := fakeDrive(t).sync(t.Context(), dir, 3, t.Logf); err != nil {
		t.Fatal(err)
	}
	got, err := photoNames(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"skhody-01.jpg", "20261220-000000-new.jpg", "20261210-000000-mid.jpg"}
	if !slices.Equal(got, want) {
		t.Errorf("photos = %v, want %v", got, want)
	}
}

func TestSyncKeepsPhotosOnFailure(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "drive")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "keep.jpg"), nil, 0o644)

	d := fakeDrive(t)
	d.key = "wrong"
	err := d.sync(t.Context(), dir, 10, t.Logf)
	if err == nil {
		t.Fatal("sync passed with a wrong key")
	}
	if strings.Contains(err.Error(), d.key) {
		t.Errorf("error leaks the key: %v", err)
	}
	if got, _ := photoNames(dir); !slices.Equal(got, []string{"keep.jpg"}) {
		t.Errorf("photos = %v after a failed sync", got)
	}
}

func TestKeyStaysPrivate(t *testing.T) {
	const key = "AIza-test-key"
	leaked := false
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		leaked = true
	}))
	defer other.Close()
	for name, handler := range map[string]http.HandlerFunc{
		"echoed in error": func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "bad key "+r.Header.Get("X-Goog-Api-Key"), http.StatusBadRequest)
		},
		"redirect": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, other.URL, http.StatusFound)
		},
		"dropped connection": func(w http.ResponseWriter, r *http.Request) {
			panic(http.ErrAbortHandler)
		},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(handler)
			defer srv.Close()
			_, err := newDrive(srv.URL, key).list(t.Context(), "folder", "")
			if err == nil {
				t.Fatal("no error")
			}
			if strings.Contains(err.Error(), key) || leaked {
				t.Errorf("key leaked, error: %v", err)
			}
		})
	}
}

func TestSelectedPhotoFromDrive(t *testing.T) {
	photos := t.TempDir()
	if err := fakeDrive(t).sync(t.Context(), filepath.Join(photos, driveDir), 10, t.Logf); err != nil {
		t.Fatal(err)
	}
	files, err := (&builder{photoDir: photos, used: map[string]bool{}}).site()
	if err != nil {
		t.Fatal(err)
	}
	const src = `src="/photos/drive/skhody-01.jpg"`
	if !strings.Contains(string(files["index.html"]), src) {
		t.Error("the home page does not show the selected photo")
	}
	if n := strings.Count(string(files["roboty/index.html"]), src); n != 1 {
		t.Errorf("the works page shows the selected photo %d times", n)
	}
}

func TestCrop(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 800, 600))
	if got := (crop{}).apply(img).Bounds(); got != img.Bounds() {
		t.Errorf("no crop gives %v", got)
	}
	if got, want := (crop{0.25, 0, 1, 0.5}).apply(img).Bounds(), image.Rect(200, 0, 800, 300); got != want {
		t.Errorf("crop = %v, want %v", got, want)
	}
	for page, works := range selected {
		for _, w := range works {
			if _, hide := hidden[w.DriveID]; hide || w.DriveID == "" {
				t.Errorf("%s: %s is hidden or has no Drive id", page, w.Src)
			}
			if c := w.Crop; c != (crop{}) && (c.left < 0 || c.top < 0 || c.left >= c.right || c.top >= c.bottom || c.right > 1 || c.bottom > 1) {
				t.Errorf("%s: bad crop %v", w.Src, c)
			}
		}
	}
}
