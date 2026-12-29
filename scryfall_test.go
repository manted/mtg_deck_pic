package main

import (
	"bytes"
	"errors"
	"fmt"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDownloadAndReuseImage(t *testing.T) {
	var data bytes.Buffer
	if err := png.Encode(&data, solidImage(color.White)); err != nil {
		t.Fatal(err)
	}
	calls := 0
	downloader := newScryfallDownloader()
	downloader.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Query().Get("exact") != "Card & Name" || r.URL.Query().Get("format") != "image" {
			t.Fatalf("bad request URL: %s", r.URL)
		}
		if !strings.Contains(r.Header.Get("User-Agent"), "mtg-deck-pic") || r.Header.Get("Accept") == "" {
			t.Fatal("missing API identification headers")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data.Bytes()))}, nil
	})
	dir := filepath.Join(t.TempDir(), "img")
	loader := imageLoader{directory: dir, download: downloader.download}
	for i := 0; i < 2; i++ {
		if _, err := loader.load("Card & Name"); err != nil {
			t.Fatal(err)
		}
	}
	if calls != 1 {
		t.Fatalf("downloaded %d times", calls)
	}
	if _, err := os.Stat(filepath.Join(dir, "Card & Name.png")); err != nil {
		t.Fatal(err)
	}
}

func TestFailedDownloadsDoNotPoisonCache(t *testing.T) {
	for _, test := range []struct {
		name   string
		status int
		body   io.Reader
	}{
		{"missing", 404, strings.NewReader("not found")},
		{"rate limited", 429, strings.NewReader("slow down")},
		{"server error", 500, strings.NewReader("error")},
		{"not an image", 200, strings.NewReader("<html>error</html>")},
		{"interrupted", 200, failingReader{errors.New("connection lost")}},
		{"oversized", 200, io.LimitReader(zeroReader{}, maxDownloadBytes+1)},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			downloader := newScryfallDownloader()
			downloader.client.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{StatusCode: test.status, Status: fmt.Sprint(test.status), Body: io.NopCloser(test.body)}, nil
			})
			if err := downloader.download(dir, "Card"); err == nil {
				t.Fatal("accepted failed download")
			}
			entries, err := os.ReadDir(dir)
			if err != nil || len(entries) != 0 {
				t.Fatalf("left cache artifacts: %v, %v", entries, err)
			}
		})
	}
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 0
	}
	return len(p), nil
}
