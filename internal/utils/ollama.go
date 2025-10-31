package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os/exec"
	"strings"
)

type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type OllamaResponse struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
}

const (
	ollamaApiUrl = "http://localhost:11434"
	modelName    = "llama3.2"
)

var ollamaCmd *exec.Cmd

func IsOllamaRunning() bool {
	resp, err := http.Get(ollamaApiUrl + "/api/tags")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func StartOllama() error {
	ollamaCmd = exec.Command("ollama", "serve")
	ollamaCmd.Stdout = nil
	ollamaCmd.Stderr = nil

	err := ollamaCmd.Start()
	if err != nil {
		return fmt.Errorf("failed to start ollama: %v", err)
	}
	return nil
}

func StopOllama() {
	if ollamaCmd != nil && ollamaCmd.Process != nil {
		ollamaCmd.Process.Kill()
		ollamaCmd.Wait()
	}
}

func GenerateCommitMessage(context, diff string) (string, string, error) {
	// Truncate diff if too long (keep first 3000 chars)
	if len(diff) > 3000 {
		diff = diff[:3000] + "\n... (truncated)"
	}

	prompt := fmt.Sprintf(`
			You are a helpful assistant that generates git commit messages.
			Based on the context and git diff provided, generate a clear and concise commit message.

			Context: %s
			Git Diff:
			%s

			CRITICAL INSTRUCTIONS:
			- Respond ONLY with the title and description
			- Do NOT include any explanations, greetings, or additional text.
			- Do NOT say things like "Here is the commit message" or "I've generated"
			- Use EXACTLY this format with nothing else title should always be started with TITLE: prefix and description should be DESCRIPTION: prefix like below
				TITLE: <a concise commit title, max 72 characters>
				DESCRIPTION: <a detailed description of what changed and why>

			Keep the title short and descriptive. Use conventional commits format (feat:, fix:, docs:, etc.) if appropriate and should be written in imperative mood.
			Output only the TITLE and DESCRIPTION in the specified format and nothing else.
		`, context, diff)

	reqBody := OllamaRequest{
		Model:  modelName,
		Prompt: prompt,
		Stream: false,
	}

	jsonReqBody, err := json.Marshal(reqBody)
	if err != nil {
		return "", "", fmt.Errorf("failed to marshal request body: %v", err)
	}

	url := fmt.Sprintf("%s/api/generate", ollamaApiUrl)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonReqBody))
	if err != nil {
		return "", "", fmt.Errorf("failed to create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("failed to send request: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("ollama API request failed with status code %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", err
	}

	var apiResponse OllamaResponse
	err = json.Unmarshal(body, &apiResponse)
	if err != nil {
		return "", "", fmt.Errorf("failed to unmarshal response body: %v", err)
	}

	// Parse the response
	title, description := parseCommitMessage(apiResponse.Response)

	return title, description, nil
}

func parseCommitMessage(text string) (string, string) {
	log.Println("Parsing commit message:", text)
	lines := strings.Split(text, "\n")
	log.Println("Lines:", lines)

	var title, description string
	var foundTitle, foundDesc bool

	for i, line := range lines {
		line = strings.TrimSpace(line)

		// Try to parse TITLE
		if after, found := strings.CutPrefix(line, "TITLE:"); found {
			title = strings.TrimSpace(after)
			foundTitle = true
			continue
		}

		// Try to parse DESCRIPTION
		if after, found := strings.CutPrefix(line, "DESCRIPTION:"); found {
			descStart := strings.TrimSpace(after)
			remaining := strings.TrimSpace(strings.Join(lines[i+1:], "\n"))

			if descStart != "" && remaining != "" {
				description = descStart + "\n" + remaining
			} else if descStart != "" {
				description = descStart
			} else {
				description = remaining
			}

			foundDesc = true
			break
		}
	}

	// Fallback parsing if format isn't followed
	if !foundTitle || !foundDesc {
		nonEmptyLines := make([]string, 0, len(lines))
		for _, line := range lines {
			if trimmed := strings.TrimSpace(line); trimmed != "" {
				nonEmptyLines = append(nonEmptyLines, trimmed)
			}
		}

		if len(nonEmptyLines) > 0 {
			if !foundTitle {
				title = nonEmptyLines[0]
			}
			if !foundDesc && len(nonEmptyLines) > 1 {
				description = strings.Join(nonEmptyLines[1:], "\n")
			}
		}
	}

	return title, description
}
