package main

import (
	"bytes"
	"fmt"
	"image"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

const maxDownloadBytes = 20 << 20

type scryfallDownloader struct {
	client      *http.Client
	endpoint    string
	nextRequest time.Time
}

func newScryfallDownloader() *scryfallDownloader {
	return &scryfallDownloader{
		client:   &http.Client{Timeout: 30 * time.Second},
		endpoint: "https://api.scryfall.com/cards/named",
	}
}

// Downloads are sequential and spaced out; only complete, decodable images
// become cache entries, so a failed request can be retried on the next run.
func (downloader *scryfallDownloader) download(directory, cardName string) error {
	if err := validateFilename(cardName); err != nil {
		return err
	}
	params := url.Values{"format": {"image"}, "version": {"normal"}, "exact": {cardName}}
	request, err := http.NewRequest(http.MethodGet, downloader.endpoint+"?"+params.Encode(), nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", "mtg-deck-pic/1.0 (https://github.com/manted/mtg_deck_pic)")
	request.Header.Set("Accept", "image/jpeg,image/png,application/json;q=0.9,*/*;q=0.8")
	if delay := time.Until(downloader.nextRequest); delay > 0 {
		time.Sleep(delay)
	}
	downloader.nextRequest = time.Now().Add(100 * time.Millisecond)
	response, err := downloader.client.Do(request)
	if err != nil {
		return fmt.Errorf("download %q: %w", cardName, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download %q: HTTP %s", cardName, response.Status)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxDownloadBytes+1))
	if err != nil {
		return err
	}
	if len(data) > maxDownloadBytes {
		return fmt.Errorf("image for %q exceeds %d bytes", cardName, maxDownloadBytes)
	}
	_, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("invalid image for %q: %w", cardName, err)
	}
	extension := ".jpg"
	if format == "png" {
		extension = ".png"
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(directory, ".download-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), filepath.Join(directory, cardName+extension))
}
