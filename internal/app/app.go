package app

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/abrialstha/gcs/internal/utils"
)

func Exec() {
	if !utils.IsGitRepo() {
		log.Printf("Error: Not a git repository")
		os.Exit(1)
	}

	diff, err := utils.GetGitDiff()
	if err != nil {
		log.Printf("Error getting git diff: %v\n", err)
		os.Exit(1)
	}

	if diff == "" {
		log.Printf("No changes detected to commit")
		os.Exit(0)
	}

	wasRunning := utils.IsOllamaRunning()
	if !wasRunning {
		err := utils.StartOllama()
		if err != nil {
			log.Printf("Error starting Ollama: %v\n", err)
			os.Exit(1)
		}

		defer func() {
			utils.StopOllama()
			log.Println("✓ Ollama stopped")
		}()
	}

	reader := bufio.NewReader(os.Stdin)

	// Ask user for context
	fmt.Println("\n=== Git Commit Generator ===")
	fmt.Println("\nPlease describe the changes you made:")
	context, _ := reader.ReadString('\n')
	context = strings.TrimSpace(context)

	// Generate commit message
	fmt.Println("\nGenerating commit message...")
	title, description, err := utils.GenerateCommitMessage(context, diff)
	if err != nil {
		fmt.Printf("Error generating commit message: %v\n", err)
		os.Exit(1)
	}

	// Show and confirm title
	fmt.Printf("\n--- Commit Title ---\n%s\n", title)
	fmt.Print("\nDo you want to change the title? (y/n): ")
	response, _ := reader.ReadString('\n')
	response = strings.TrimSpace(strings.ToLower(response))

	if response == "y" || response == "yes" {
		fmt.Print("Enter new title: ")
		newTitle, _ := reader.ReadString('\n')
		title = strings.TrimSpace(newTitle)
	}

	// Show and confirm description
	fmt.Printf("\n--- Commit Description ---\n%s\n", description)
	fmt.Print("\nDo you want to change the description? (y/n): ")
	response, _ = reader.ReadString('\n')
	response = strings.TrimSpace(strings.ToLower(response))

	if response == "y" || response == "yes" {
		fmt.Println("Enter new description (press Ctrl+D when done):")
		descLines := []string{}
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			descLines = append(descLines, scanner.Text())
		}
		description = strings.Join(descLines, "\n")
	}

	// Create full commit message
	commitMsg := title
	if description != "" {
		commitMsg += "\n\n" + description
	}

	// Confirm commit
	fmt.Print("\nProceed with commit? (y/n): ")
	response, _ = reader.ReadString('\n')
	response = strings.TrimSpace(strings.ToLower(response))

	if response == "y" || response == "yes" {
		err = utils.GitCommit(commitMsg)
		if err != nil {
			fmt.Printf("Error creating commit: %v\n", err)
			os.Exit(1)
		}

		log.Println("\n✓ Commit created successfully!")
	} else {
		log.Println("\nCommit cancelled")
	}
}
