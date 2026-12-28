package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"log"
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
	folderType       = "application/vnd.google-apps.folder"
	photoWidth       = 1600
	newPhotos        = 25 // shown besides the selected ones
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

var thumbSize = regexp.MustCompile(`=s\d+$`)

// list returns the direct children of a folder: images and subfolders.
func (d *drive) list(folder, resourceKey string) ([]driveFile, error) {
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
		req, err := http.NewRequest(http.MethodGet, d.api+"?"+q.Encode(), nil)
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
		return nil, fmt.Errorf("%s: %s", res.Status, strings.ReplaceAll(string(msg), d.key, "[key]"))
	}
	return res.Body, nil
}

// images collects the images of a folder and its subfolders, newest first,
// without the unwanted ones.
func (d *drive) images(folder, resourceKey string) ([]driveFile, error) {
	var images []driveFile
	queue := []driveFile{{ID: folder, ResourceKey: resourceKey}}
	for len(queue) > 0 {
		dir := queue[0]
		queue = queue[1:]
		files, err := d.list(dir.ID, dir.ResourceKey)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			why := hidden[f.ID]
			if _, ok := selectedFile(f); !ok && downloaded.MatchString(f.Name) {
				why = "named like a picture from the web"
			}
			switch {
			case why != "":
				log.Printf("not shown: %q (%s): %s", f.Name, f.ID, why)
			case f.MimeType == folderType:
				queue = append(queue, f)
			default:
				images = append(images, f)
			}
		}
	}
	slices.SortFunc(images, func(a, b driveFile) int { return b.CreatedTime.Compare(a.CreatedTime) })
	return images, nil
}

func selectedFile(f driveFile) (Work, bool) {
	return findSelected(func(w Work) bool { return w.DriveID == f.ID })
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
func (d *drive) download(f driveFile, c crop, path string) error {
	if f.ThumbnailLink == "" {
		return errors.New("Drive has no preview of it yet")
	}
	link := thumbSize.ReplaceAllString(f.ThumbnailLink, fmt.Sprintf("=s%d", photoWidth))
	req, err := http.NewRequest(http.MethodGet, link, nil)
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
	var out bytes.Buffer
	if err := jpeg.Encode(&out, c.apply(img), &jpeg.Options{Quality: 82}); err != nil {
		return err
	}
	return os.WriteFile(path, out.Bytes(), 0o644)
}

// sync fills dir with the selected photos and the newest others, up to limit.
// If the folder cannot be read, dir stays as it was.
func (d *drive) sync(dir string, limit int) error {
	images, err := d.images(driveFolder, driveResourceKey)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	saved := 0
	for _, f := range images {
		w, ok := selectedFile(f)
		name := w.Src
		if !ok {
			if limit == 0 {
				continue
			}
			limit--
			// The date first, so that sorting by name is sorting by age.
			name = f.CreatedTime.UTC().Format("20060102-150405") + "-" + f.ID + ".jpg"
		}
		if err := d.download(f, w.Crop, filepath.Join(dir, name)); err != nil {
			log.Printf("skipped photo %q: %v", f.Name, err)
			continue
		}
		saved++
	}
	if saved == 0 {
		return errors.New("no photos could be downloaded from Drive")
	}
	return nil
}

func syncPhotos(dir string) error {
	key := strings.TrimSpace(os.Getenv("GOOGLE_API_KEY"))
	if key == "" {
		return errors.New("set GOOGLE_API_KEY to download photos, see README.md")
	}
	return newDrive(driveAPI, key).sync(dir, newPhotos)
}
