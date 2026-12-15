// Package download
// download with the tool git, e.g: git clone, git pull
package download

import (
	"fmt"
	"os/exec"
	"strings"

	"ryvst/pkg/colour"
	"ryvst/pkg/unix"
)

func gitClone(repoURL string, dest string) error {
	colour.Info(3, "Cloning %s\n", repoURL)
	_, err := exec.Command("git", "clone", repoURL, dest).Output()
	if err != nil {
		return err
	}
	return nil
}

func gitPull(repoURL string, dest string) error {
	colour.Info(3, "Updating %s\n", repoURL)
	cmd := exec.Command("git", "pull")
	cmd.Dir = dest
	output, err := cmd.CombinedOutput()
	if err != nil {
		// TODO, unfortunately, this work only on english system...
		// go-git/v5 can check for sentinel errors
		if strings.Contains(string(output), "current branch") {
			return nil
		}
		return fmt.Errorf("git pull failed: %w\nOutput: %s", err, string(output))
	}
	return nil
}

func Git(repoURL string, dest string) error {
	if !unix.PathExist(dest) {
		return gitClone(repoURL, dest)
	}
	return gitPull(repoURL, dest)
}
