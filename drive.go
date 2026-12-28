package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// The Drive folder where the workshop drops photos of finished work. It is
// shared by link, so an API key without any account access is enough.
const (
	driveAPI         = "https://www.googleapis.com/drive/v3/files"
	driveFolder      = "0BxSDKLv_aQhDckNzdUp4YkdEdTA"
	driveResourceKey = "0-YW3GqPbMLtuaUYp1wRXSNA"
	driveDir         = "drive" // subdirectory of photos for them
	folderType       = "application/vnd.google-apps.folder"
	photoWidth       = 1600
	maxFolders       = 500
)

type driveFile struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	MimeType      string    `json:"mimeType"`
	CreatedTime   time.Time `json:"createdTime"`
	ResourceKey   string    `json:"resourceKey"`
	ThumbnailLink string    `json:"thumbnailLink"`
}

type drive struct {
	api, key string
	client   *http.Client
}

func newDrive(api, key string) *drive {
	return &drive{api: api, key: key, client: &http.Client{
		Timeout: time.Minute,
		// Go repeats custom headers after a redirect, so the key could reach
		// another host.
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if req.Header.Get("X-Goog-Api-Key") != "" {
				return errors.New("Drive API answered with a redirect")
			}
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			return nil
		},
	}}
}

var (
	safeID    = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	thumbSize = regexp.MustCompile(`=s\d+$`)
)

// list returns the direct children of a folder: images and subfolders.
func (d *drive) list(ctx context.Context, folder, resourceKey string) ([]driveFile, error) {
	var files []driveFile
	for token := ""; ; {
		q := url.Values{
			"q":        {fmt.Sprintf("'%s' in parents and trashed = false and (mimeType contains 'image/' or mimeType = '%s')", folder, folderType)},
			"fields":   {"nextPageToken,files(id,name,mimeType,createdTime,resourceKey,thumbnailLink)"},
			"pageSize": {"1000"},
		}
		if token != "" {
			q.Set("pageToken", token)
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.api+"?"+q.Encode(), nil)
		if err != nil {
			return nil, err
		}
		// Headers, not the query: URLs end up in error messages and logs.
		req.Header.Set("X-Goog-Api-Key", d.key)
		if resourceKey != "" {
			req.Header.Set("X-Goog-Drive-Resource-Keys", folder+"/"+resourceKey)
		}
		body, err := d.get(req)
		if err != nil {
			return nil, fmt.Errorf("list Drive folder: %w", err)
		}
		var page struct {
			NextPageToken string      `json:"nextPageToken"`
			Files         []driveFile `json:"files"`
		}
		err = json.NewDecoder(body).Decode(&page)
		body.Close()
		if err != nil {
			return nil, fmt.Errorf("list Drive folder: %w", err)
		}
		files = append(files, page.Files...)
		if token = page.NextPageToken; token == "" {
			return files, nil
		}
	}
}

func (d *drive) get(req *http.Request) (io.ReadCloser, error) {
	res, err := d.client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 500))
		res.Body.Close()
		text := string(msg)
		if d.key != "" {
			text = strings.ReplaceAll(text, d.key, "[key]")
		}
		return nil, fmt.Errorf("%s: %s", res.Status, text)
	}
	return res.Body, nil
}

// images collects the images of a folder and its subfolders, newest first,
// without the hidden ones.
func (d *drive) images(ctx context.Context, folder, resourceKey string, logf func(string, ...any)) ([]driveFile, error) {
	var images []driveFile
	queue := []driveFile{{ID: folder, ResourceKey: resourceKey}}
	seen := map[string]bool{folder: true}
	for len(queue) > 0 {
		dir := queue[0]
		queue = queue[1:]
		files, err := d.list(ctx, dir.ID, dir.ResourceKey)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			if !safeID.MatchString(f.ID) || seen[f.ID] {
				continue
			}
			seen[f.ID] = true
			if why, hide := hidden[f.ID]; hide {
				logf("not shown: %q (%s): %s", f.Name, f.ID, why)
				continue
			}
			if f.MimeType != folderType {
				images = append(images, f)
			} else if queue = append(queue, f); len(seen)-len(images) > maxFolders {
				return nil, fmt.Errorf("more than %d folders in Drive", maxFolders)
			}
		}
	}
	slices.SortFunc(images, func(a, b driveFile) int {
		return cmp.Or(b.CreatedTime.Compare(a.CreatedTime), cmp.Compare(a.ID, b.ID))
	})
	return images, nil
}

// apply returns the part of img inside the crop.
func (c crop) apply(img image.Image) image.Image {
	sub, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	})
	if c == (crop{}) || !ok {
		return img
	}
	b := img.Bounds()
	at := func(size int, f float64) int { return int(math.Round(float64(size) * f)) }
	return sub.SubImage(image.Rect(
		b.Min.X+at(b.Dx(), c.left), b.Min.Y+at(b.Dy(), c.top),
		b.Min.X+at(b.Dx(), c.right), b.Min.Y+at(b.Dy(), c.bottom)))
}

// download saves a web-sized copy. Google renders it, which also covers HEIC
// photos from phones. Encoding it again drops all metadata, such as the
// location of a client's home.
func (d *drive) download(ctx context.Context, f driveFile, c crop, path string) error {
	if f.ThumbnailLink == "" {
		return errors.New("Drive has no preview of it yet")
	}
	link := thumbSize.ReplaceAllString(f.ThumbnailLink, fmt.Sprintf("=s%d", photoWidth))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return err
	}
	body, err := d.get(req)
	if err != nil {
		return err
	}
	defer body.Close()
	img, _, err := image.Decode(body)
	if err != nil {
		return err
	}
	img = c.apply(img)
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := jpeg.Encode(out, img, &jpeg.Options{Quality: 82}); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// publishable drops pictures saved from the web from images, sorted newest
// first, and cuts the rest to limit. The selected photos stay however old they are.
func publishable(images []driveFile, limit int, logf func(string, ...any)) []driveFile {
	var kept []driveFile
	for _, f := range images {
		if _, ok := selectedWork(f.ID); !ok {
			if downloaded.MatchString(f.Name) {
				logf("not shown: %q (%s): named like a picture from the web", f.Name, f.ID)
				continue
			}
			if limit == 0 {
				continue
			}
			limit--
		}
		kept = append(kept, f)
	}
	return kept
}

// sync replaces dir with the newest photos from Drive. On any failure to read
// the folder, or if it yields no photos, dir stays as it was.
func (d *drive) sync(ctx context.Context, dir string, limit int, logf func(string, ...any)) error {
	images, err := d.images(ctx, driveFolder, driveResourceKey, logf)
	if err != nil {
		return err
	}
	images = publishable(images, limit, logf)
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dir), ".photos-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := os.Chmod(tmp, 0o755); err != nil {
		return err
	}
	saved := 0
	for _, f := range images {
		// The date first, so that sorting by name is sorting by age.
		name := f.CreatedTime.UTC().Format("20060102-150405") + "-" + f.ID + ".jpg"
		w, ok := selectedWork(f.ID)
		if ok {
			name = w.Src
		}
		if err := d.download(ctx, f, w.Crop, filepath.Join(tmp, name)); err != nil {
			logf("skipped photo %q: %v", f.Name, err)
			os.Remove(filepath.Join(tmp, name))
			continue
		}
		saved++
	}
	if saved == 0 {
		return errors.New("no photos could be downloaded from Drive")
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.Rename(tmp, dir); err != nil {
		return err
	}
	logf("%d photos from Drive", saved)
	return nil
}

func syncPhotos(dir string, limit int, logf func(string, ...any)) error {
	key := strings.TrimSpace(os.Getenv("GOOGLE_API_KEY"))
	if key == "" {
		return errors.New("set GOOGLE_API_KEY to download photos, see README.md")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	d := newDrive(driveAPI, key)
	return d.sync(ctx, dir, limit, logf)
}
