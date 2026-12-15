package download

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"ryvst/pkg/colour"
)

func newHTTPClient() *http.Client {
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second, // send keep-alive all the 30sec
		}).DialContext,

		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	return &http.Client{
		Transport: transport,
		Timeout:   0 * time.Second, // disable timeout
	}
}

// DefaultHTTPClient some Network/Site are slow... Tor power?
var DefaultHTTPClient = newHTTPClient()

func WriteToDisk(resp *http.Response, dest string) error {
	file, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer func() { _ = file.Close() }()

	size, erro := io.Copy(file, resp.Body)
	if erro != nil {
		fmt.Println("Downloading is too long...", dest)
		return fmt.Errorf("failed to write to file: %w", erro)
	}
	colour.Info(4, "%s | %d bytes written\n", filepath.Base(dest), size)
	return nil
}

func HTTPS(url string, dest string) error {
	colour.Info(3, "Downloading %s...\n", url)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("err network %v", err)
	}

	resp, err := DefaultHTTPClient.Do(req)
	if resp != nil {
		defer func() { _ = resp.Body.Close() }()
	}
	if err != nil {
		return fmt.Errorf("http request failed: %w", err) // FIXED: was returning nil
	}

	// FIXED: Check for non-2xx status codes before writing to disk
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	error := WriteToDisk(resp, dest)
	if error != nil {
		return fmt.Errorf("failed to write to disk: %w", err)
	}
	return nil
}
