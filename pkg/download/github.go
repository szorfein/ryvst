// Package download
// This part works for url using github.com
package download

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	fake "github.com/lib4u/fake-useragent"
)

// GitHubCommit represents the relevant part of the GitHub API commit response
type GitHubCommit struct {
	SHA string `json:"sha"`
}

// GithubMeta store metadata
type GithubMeta struct {
	Version string `json:"sha"`
	State   bool   `json:"state"`
}

// ParseGitHubArchiveURL extracts owner, repo, and ref from a GitHub archive URL
func ParseGitHubArchiveURL(url string) (owner, repo, ref string, err error) {
	// Expected format: https://github.com/{owner}/{repo}/archive/refs/{heads|tags}/{ref}.zip
	parts := strings.Split(strings.TrimRight(url, "/"), "/")
	if len(parts) < 9 {
		return "", "", "", fmt.Errorf("invalid GitHub archive URL format")
	}

	owner = parts[3]
	repo = parts[4]
	// parts[5] is "archive"
	// parts[6] is "refs"
	// parts[7] is "heads" or "tags"
	refWithZip := parts[8]
	ref = strings.TrimSuffix(refWithZip, ".zip")

	return owner, repo, ref, nil
}

// GetGitHubRefVersion queries the GitHub API to get the commit SHA for a given ref
func GetGitHubRefVersion(owner, repo, ref string) (string, error) {
	// GitHub API endpoint for the latest commit on a branch or tag
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/commits/%s", owner, repo, ref)

	fmt.Println(apiURL)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return "", fmt.Errorf("getRefversion newRequest failed %v", err)
	}

	// GitHub API requires a User-Agent header.
	// Without it, you will get a 403 Forbidden error.
	ua, err := fake.New()
	if err != nil {
		return "", fmt.Errorf("faker failed %v", err)
	}

	// By OS: fmt.Println(ua.Filter().Chrome().Os(app.IOS).Get())
	req.Header.Set("User-Agent", ua.GetRandom())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("getRefversion http.Client failed %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	var commit GitHubCommit
	if err := json.NewDecoder(resp.Body).Decode(&commit); err != nil {
		return "", fmt.Errorf("getRefversion jsonDecoder failed: %v", err)
	}

	// Return short SHA (first 7 characters) for cleaner filenames,
	// The base commit.SHA has 40-character hash
	shortSHA := commit.SHA
	if len(commit.SHA) >= 7 {
		shortSHA = commit.SHA[:7]
	}

	return shortSHA, nil
}

func writeMeta(filename string, version string, state bool) error {
	meta := GithubMeta{
		Version: version,
		State:   state,
	}

	bytes, _ := json.MarshalIndent(meta, "", "  ")
	err := os.WriteFile(filename, bytes, 0o600)
	if err != nil {
		return fmt.Errorf("error writing meta for Github: %v", err)
	}

	fmt.Println("  Meta written:", filename)
	return nil
}

// compareMetadata return true if version is different or state is false
func compareMetadata(filename string, version string) (bool, error) {
	fmt.Println("entering compareMetadata")
	bytes, err := os.ReadFile(filename)
	if err != nil {
		return false, fmt.Errorf("unable to load config file")
	}

	var config GithubMeta
	err = json.Unmarshal(bytes, &config)
	if err != nil {
		return false, fmt.Errorf("json decode error")
	}

	// Avoid to download same file twice
	if config.Version == version && config.State {
		return false, nil
	}

	return true, nil
}

func StuffForGithub(downloadURL string, cachedir string, todest string) error {
	// Parse the URL
	owner, repo, ref, err := ParseGitHubArchiveURL(downloadURL)
	if err != nil {
		return fmt.Errorf("error parsing URL: %v", err)
	}

	// Get the version (commit SHA)
	version, err := GetGitHubRefVersion(owner, repo, ref)
	if err != nil {
		return fmt.Errorf("error fetching version: %v", err)
	}

	// Use the version to name your file or track it
	// downloadFilename := fmt.Sprintf("%s-%s-%s.zip", repo, ref, version)

	// record meta
	metaDir := cachedir
	metaFile := fmt.Sprintf("%s-%s-%s-%s", owner, repo, ref, "metadata.json")
	metaData := filepath.Join(metaDir, metaFile)

	if _, err := os.Stat(metaData); os.IsNotExist(err) {
		fmt.Println("Path doest exist yet:", metaData)

		baseMeta := filepath.Base(metaData)
		err = os.MkdirAll(baseMeta, 0o700)
		if err != nil {
			return fmt.Errorf("dir MkdirAll failed: %v", err)
		}

		// Download the file here
		fmt.Printf("Downloading %s...\n", repo)
		err := HTTPS(downloadURL, todest)
		if err != nil {
			return fmt.Errorf("err downloaded github %v", err)
		}

		err = writeMeta(metaData, version, true)
		if err != nil {
			return fmt.Errorf("err writing meta %v", err)
		}

		return nil
	}

	// Else file metadata exist
	// We compare the version or a state = false, download the file if the matches fail
	okDownload, err := compareMetadata(metaData, version)
	if err != nil {
		return fmt.Errorf("compareMeta failed: %v", err)
	}

	if !okDownload {
		fmt.Printf("Alrealy downloaded this version of %s, skipping\n", repo)
		return nil
	}

	// Download the file here
	fmt.Printf(">>>> Downloading %s...\n", repo)
	err = HTTPS(downloadURL, todest)
	if err != nil {
		return err
	}

	err = writeMeta(metaData, version, true)
	if err != nil {
		return fmt.Errorf("err writing meta: %v", err)
	}

	fmt.Printf("Repository: %s/%s\n", owner, repo)
	fmt.Printf("Ref: %s\n", ref)
	fmt.Printf("Version (Commit SHA): %s\n", version)
	//fmt.Printf("Suggested download filename: %s\n", downloadFilename)
	fmt.Printf("Actual download URL: %s\n", downloadURL)
	return nil
}
