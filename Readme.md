# Git Commit Generator CLI

An intelligent CLI tool that generates meaningful git commit messages using local AI models. Never struggle with writing commit messages again!

## Features

- 🤖 **AI-Powered**: Uses Ollama to generate contextual commit messages
- 🔒 **100% Local**: Your code never leaves your machine
- ⚡ **Auto-Start/Stop**: Automatically manages Ollama server lifecycle
- 💬 **Interactive**: Review and modify generated messages before committing
- 📝 **Smart Parsing**: Handles various AI response formats intelligently
- 🎯 **Conventional Commits**: Follows best practices (feat:, fix:, docs:, etc.)

## Demo

```bash
$ gcs

Starting Ollama server...
✓ Ollama started successfully

=== Git Commit Generator ===

Please describe the changes you made:
> Added user authentication with JWT

Generating commit message...

--- Commit Title ---
feat: implement JWT-based user authentication

Do you want to change the title? (y/n): n

--- Commit Description ---
Add JWT token generation and validation for secure user authentication.
Includes middleware for protected routes and login endpoint.

Do you want to change the description? (y/n): n

Proceed with commit? (y/n): y

✓ Commit created successfully!

Stopping Ollama server...
✓ Ollama stopped
```

## Prerequisites

- **Go** 1.16 or higher
- **Git** installed and configured
- **Ollama** installed on your system

## Installation

### 1. Install Ollama

#### macOS
```bash
brew install ollama
```

#### Linux
```bash
curl -fsSL https://ollama.com/install.sh | sh
```

#### Windows
Download from [ollama.com/download](https://ollama.com/download)

### 2. Pull an AI Model

Choose one of these models (recommended: llama3.2 for speed):

```bash
# Fast and efficient (2GB) - Recommended
ollama pull llama3.2

# Code-focused (3.8GB)
ollama pull codellama

# High quality (4.1GB)
ollama pull mistral

# Larger, better quality (4.7GB)
ollama pull llama3.1
```

### 3. Build the Application

```bash
# Clone the repository
git clone <your-repo-url>
cd gcs

# Build
go build -o gcs

# (Optional) Install globally
sudo mv gcs /usr/local/bin/
```

## Usage

### Basic Usage

```bash
# Make some changes to your code
git add .

# Run the generator
gcs
```

### Configuration

Change the AI model by editing the `modelName` constant in `main.go` (line 18):

```go
const (
    ollamaAPIURL = "http://localhost:11434/api/generate"
    modelName    = "llama3.2"  // Change this to your preferred model
)
```

### Workflow

1. **Make Changes**: Edit your code as usual
2. **Stage Changes**: `git add .` (or stage specific files)
3. **Run Tool**: `gcs`
4. **Provide Context**: Describe what you changed
5. **Review**: Check the generated title and description
6. **Modify**: Optionally edit the title or description
7. **Commit**: Confirm to create the commit

## How It Works

1. **Smart Server Management**: Checks if Ollama is running; starts it if needed
2. **Git Integration**: Reads your staged (or unstaged) changes
3. **AI Generation**: Sends context + diff to local AI model
4. **Intelligent Parsing**: Extracts title and description from AI response
5. **Interactive Review**: Lets you review and modify before committing
6. **Auto Cleanup**: Stops Ollama if it was started by the tool

## Model Recommendations

| Model | Size | Speed | Quality | Use Case |
|-------|------|-------|---------|----------|
| **llama3.2** | 2GB | ⚡⚡⚡ | ⭐⭐⭐ | Daily commits (recommended) |
| **codellama** | 3.8GB | ⚡⚡ | ⭐⭐⭐⭐ | Code-heavy changes |
| **mistral** | 4.1GB | ⚡⚡ | ⭐⭐⭐⭐⭐ | Best quality |
| **llama3.1** | 4.7GB | ⚡ | ⭐⭐⭐⭐⭐ | Complex changes |

## Troubleshooting

### Ollama won't start
```bash
# Verify Ollama is installed
ollama --version

# Try starting manually
ollama serve
```

### Model not found
```bash
# List installed models
ollama list

# Pull the model you want
ollama pull llama3.2
```

### Poor commit messages
- Try a different model (mistral or codellama work well)
- Provide more detailed context when prompted
- The AI learns from the git diff, so meaningful variable/function names help

### Permission denied
```bash
# Make the binary executable
chmod +x gcs

# Or install globally
sudo mv gcs /usr/local/bin/
```

## Advanced Usage

### Using with Pre-existing Ollama Instance

If Ollama is already running, the tool will detect it and use it without stopping it when finished:

```bash
# Terminal 1
ollama serve

# Terminal 2
gcs  # Will use existing Ollama instance
```

### Custom Commit Editing

When prompted to change title or description:
- **Title**: Single line input
- **Description**: Multi-line input (press Ctrl+D when done on Unix, Ctrl+Z on Windows)

## Why Local AI?

- ✅ **Privacy**: Your code never leaves your machine
- ✅ **Free**: No API costs or rate limits
- ✅ **Fast**: No network latency
- ✅ **Offline**: Works without internet
- ✅ **Control**: Choose your preferred model

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT License - feel free to use this in your projects!

## Acknowledgments

- [Ollama](https://ollama.com/) for making local AI accessible
- Built with Go and powered by open-source LLMs

---

**Made with ❤️ for developers who want better commit messages**