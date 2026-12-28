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

// fakeDrive serves the main folder, two pages of the folder for the site and
// one subfolder of it.
func fakeDrive(t *testing.T) *drive {
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	photo := func(id string, d int) driveFile {
		return driveFile{ID: id, Name: id, MimeType: "image/heic", CreatedTime: day(d), ThumbnailLink: srv.URL + "/thumb/" + id + "=s220"}
	}
	selectedPhoto := func(id string, d int) driveFile {
		f := photo(id, d)
		f.Name = "skhody-01.jpg"
		return f
	}
	mux.HandleFunc("/files", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Goog-Api-Key") != "secret" || strings.Contains(r.URL.RawQuery, "secret") {
			http.Error(w, "bad key", http.StatusForbidden)
			return
		}
		q, keys := r.FormValue("q"), r.Header.Get("X-Goog-Drive-Resource-Keys")
		page := map[string]any{}
		switch {
		case strings.HasPrefix(q, "'"+driveFolder+"' in parents") && keys == driveFolder+"/"+driveResourceKey:
			page["files"] = []driveFile{photo("private", 25), {ID: "other", Name: "Двері", MimeType: folderType}, {ID: "site", Name: "для сайту ", MimeType: folderType, ResourceKey: "s"}}
		case strings.HasPrefix(q, "'site' in parents") && keys == "site/s" && r.FormValue("pageToken") == "":
			page["nextPageToken"] = "2"
			page["files"] = []driveFile{photo("old", 1), {ID: "sub", MimeType: folderType, ResourceKey: "k"}}
		case strings.HasPrefix(q, "'site' in parents") && r.FormValue("pageToken") == "2":
			page["files"] = []driveFile{photo("new", 20), {ID: "nothumb", MimeType: "image/png", CreatedTime: day(21)}, photo("../evil", 22)}
		case strings.HasPrefix(q, "'sub' in parents") && keys == "sub/k":
			page["files"] = []driveFile{photo("mid", 10), selectedPhoto("a", 0), selectedPhoto("b", -1)}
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
