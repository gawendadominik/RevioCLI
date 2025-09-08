# Revio CLI

**Revio** is an interactive Git CLI tool that provides a modern, app-like interface for Git operations. Built with Go and featuring a beautiful TUI (Terminal User Interface), Revio makes Git operations more intuitive and visually appealing.

## Features

- 🎨 **Modern TUI Interface** - Beautiful, app-like terminal interface with blue and purple color scheme
- 📊 **Interactive Git Status** - Visual representation of repository status with color-coded file changes
- 💾 **Smart Commit Workflow** - Interactive commit form with confirmation steps
- 🐳 **Docker Support** - Build and run in Docker containers
- ⚡ **Fast & Lightweight** - Built with Go for optimal performance

## Installation

### Using Docker Compose (Recommended)

```bash
# Clone the repository
git clone <repository-url>
cd RevioCLI

# Start development environment
make dev

# Enter the development container
make shell

# Build the application
make build

# Run the application
./revio
```

### Quick Start

```bash
# Start development environment and build
make dev
make build

# Run the application
./revio
```

## Usage

### Main Command

```bash
./revio
```

Displays the Revio banner and available commands.

### Version

```bash
./revio v
```

Shows the current version (`v0.1 alpha`).

### Git Status

```bash
./revio git.status
```

Shows a beautiful, color-coded display of:

- Current branch
- Remote information
- File changes with status icons:
  - `+` (green) - Added files
  - `~` (yellow) - Modified files
  - `-` (red) - Deleted files

### Git Save

```bash
./revio git.save
```

Interactive commit workflow:

1. Shows current branch information
2. Interactive form to enter commit message
3. Confirmation screen with summary
4. Executes `git add . && git commit -m "message"`
5. Success confirmation

## Commands Reference

| Command            | Description                        |
| ------------------ | ---------------------------------- |
| `revio`            | Show banner and available commands |
| `revio v`          | Display version                    |
| `revio git.status` | Show Git repository status         |
| `revio git.save`   | Interactive commit workflow        |

## Development

### Project Structure

```
revio/
├── cmd/
│   └── main.go              # Main application entry point
├── internal/
│   ├── git/                 # Git operations
│   │   ├── operations.go     # Git status and basic operations
│   │   └── commit_form.go   # Interactive commit form
│   └── ui/                   # TUI components
│       └── styles.go         # Styling and UI components
├── go.mod                    # Go module definition
├── Dockerfile               # Docker build configuration
├── Makefile                 # Build automation
└── README.md                # This file
```

### Available Make Commands

```bash
make dev          # Start development environment with Docker Compose
make shell        # Open shell in development container
make build        # Build revio binary for current platform
make build-all    # Build revio binaries for all platforms in dist/
make run          # Run revio binary
make test         # Run tests in Docker container
make clean        # Clean build artifacts and containers
make help         # Show available commands
```

### Building for Multiple Platforms

The project includes a build script that creates binaries for multiple platforms:

```bash
# Build for all platforms
make build-all

# Or run the build script directly in the container
docker compose exec revio-dev ./build.sh
```

This will create binaries in the `dist/` directory with names like:

- `revio-v0.1-alpha-darwin-amd64` (macOS Intel)
- `revio-v0.1-alpha-darwin-arm64` (macOS Apple Silicon)
- `revio-v0.1-alpha-linux-amd64` (Linux Intel)
- `revio-v0.1-alpha-linux-arm64` (Linux ARM)
- `revio-v0.1-alpha-windows-amd64.exe` (Windows Intel)
- `revio-v0.1-alpha-windows-arm64.exe` (Windows ARM)

### Testing

The project includes a test repository (`test-repo/`) for testing Git functionality:

```bash
# Navigate to test repository
cd test-repo

# Test git status
../dist/revio-v0.1-alpha-darwin-amd64 git.status

# Test interactive commit
../dist/revio-v0.1-alpha-darwin-amd64 git.save
```

The test repository contains sample files and Git history for testing all revio features.

### Dependencies

- **cobra** - CLI framework
- **bubbletea** - TUI framework
- **lipgloss** - Styling and colors
- **bubbles** - TUI components
- **go-git** - Git operations

### Docker Compose Services

The project includes two Docker Compose services:

- **revio-dev**: Development environment with Go tools, git, and hot reloading
- **revio-build**: Build service for creating production binaries

Both services mount the project directory for live development and building.

## Color Scheme

Revio uses a modern blue and purple color palette:

- **Primary Blue**: `#4A90E2` - Main UI elements
- **Secondary Purple**: `#9B59B6` - Accent elements
- **Success Green**: `#27AE60` - Success messages
- **Warning Yellow**: `#F39C12` - Warning messages
- **Error Red**: `#E74C3C` - Error messages

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test with `make build` and `make run`
5. Submit a pull request

## License

This project is licensed under the MIT License.

## Version

Current version: `v0.1 alpha`
