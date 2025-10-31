package utils

import (
	"log"
	"os"
	"os/exec"
)

func IsGitRepo() bool {
	cmd := exec.Command("git", "diff", "--cached")
	err := cmd.Run()
	if err != nil {
		log.Printf("Error: %v", err)
	}
	return err == nil
}

func GetGitDiff() (string, error) {
	cmd := exec.Command("git", "diff", "--cached")
	output, err := cmd.Output()
	if err != nil {
		log.Printf("Error: %v", err)
		return "", err
	}

	// If nothing is staged, get unstaged changes
	if len(output) == 0 {
		cmd = exec.Command("git", "diff")
		output, err = cmd.Output()
		if err != nil {
			return "", err
		}
	}

	return string(output), err
}

func GitCommit(message string) error {
	cmd := exec.Command("git", "commit", "-m", message)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	if err != nil {
		log.Printf("Error: %v", err)
		return err
	}
	return nil
}
