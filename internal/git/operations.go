package git

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/go-git/go-git/v5"
	"revio/internal/ui"
)

type GitStatus struct {
	Branch     string
	Remote     string
	Files      []FileStatus
	HasChanges bool
}

type FileStatus struct {
	Status string
	Path   string
}

type CommitModel struct {
	message    string
	cursor     int
	confirming bool
	confirmed  bool
	err        error
}

func ShowStatus() {
	status, err := getGitStatus()
	if err != nil {
		ui.ShowError(fmt.Sprintf("Failed to get Git status: %v", err))
		return
	}

	// Header z napisem jak "your current location" - większa czcionka i mniejszy odstęp
	fmt.Println()
	fmt.Println(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#4A90E2")).
		Bold(true).
		Margin(0, 0, 0, 0).
		Render("RevioCLI Git manager"))
	fmt.Print(ui.SubtitleStyle.Foreground(lipgloss.Color("#9B59B6")).Render("Changes status in your git repository"))
	fmt.Println()
	fmt.Println()

	// Get current directory - tylko nazwa folderu
	currentDir, err := os.Getwd()
	if err != nil {
		currentDir = "unknown"
	} else {
		// Pobierz tylko nazwę folderu (ostatni element ścieżki)
		parts := strings.Split(currentDir, "/")
		if len(parts) > 0 {
			currentDir = parts[len(parts)-1]
		}
	}

	// Show current directory, branch and remote info
	fmt.Printf("Current directory: %s\n", ui.CommandStyle.Render(currentDir))
	fmt.Printf("Status on branch: %s\n", ui.CommandStyle.Render(status.Branch))
	if status.Remote != "" {
		fmt.Printf("Remote: %s\n", ui.SubtitleStyle.Render(status.Remote))
	}
	
	// Większy odstęp między branchem a listą
	fmt.Println()
	fmt.Println()

	if !status.HasChanges {
		ui.ShowSuccess("Working directory is clean")
		return
	}

	// Show file changes using bubbles table
	headers := []string{"Status", "File"}
	var rows [][]string

	for _, file := range status.Files {
		rows = append(rows, []string{file.Status, file.Path})
	}

	ui.ShowTable(headers, rows)
}

func SaveChanges() {
	status, err := getGitStatus()
	if err != nil {
		ui.ShowError(fmt.Sprintf("Failed to get Git status: %v", err))
		return
	}

	if !status.HasChanges {
		ui.ShowWarning("No changes to commit")
		return
	}

	// Show current branch
	ui.ShowBox("Current Branch", fmt.Sprintf("Branch: %s", status.Branch))

	// Run interactive commit form
	p := tea.NewProgram(CommitModel{}, tea.WithAltScreen())
	model, err := p.Run()
	if err != nil {
		ui.ShowError(fmt.Sprintf("Failed to run commit form: %v", err))
		return
	}

	commitModel := model.(CommitModel)
	if !commitModel.confirmed {
		ui.ShowWarning("Commit cancelled")
		return
	}

	// Execute git commands
	if err := executeGitCommit(commitModel.message); err != nil {
		ui.ShowError(fmt.Sprintf("Failed to commit: %v", err))
		return
	}

	ui.ShowSuccess("Commit saved 🎉")
}

// CommitModel methods for bubbletea
func (m CommitModel) Init() tea.Cmd {
	return nil
}

func (m CommitModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.confirming {
			switch msg.String() {
			case "y", "Y":
				m.confirmed = true
				return m, tea.Quit
			case "n", "N", "esc":
				return m, tea.Quit
			}
		} else {
			switch msg.String() {
			case "ctrl+c", "esc":
				return m, tea.Quit
			case "enter":
				if strings.TrimSpace(m.message) != "" {
					m.confirming = true
					return m, nil
				}
			case "backspace":
				if len(m.message) > 0 {
					m.message = m.message[:len(m.message)-1]
				}
			default:
				if len(msg.String()) == 1 {
					m.message += msg.String()
				}
			}
		}
	}
	return m, nil
}

func (m CommitModel) View() string {
	if m.confirming {
		return m.confirmView()
	}
	return m.inputView()
}

func (m CommitModel) inputView() string {
	s := strings.Builder{}
	
	s.WriteString(ui.TitleStyle.Render("Commit Message"))
	s.WriteString("\n\n")
	
	s.WriteString("Enter your commit message:\n")
	s.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#4A90E2")).Render("> "))
	s.WriteString(m.message)
	s.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#9B59B6")).Render("|"))
	s.WriteString("\n\n")
	
	s.WriteString(ui.DescriptionStyle.Render("Press Enter to continue, Esc to cancel"))
	
	return s.String()
}

func (m CommitModel) confirmView() string {
	s := strings.Builder{}
	
	s.WriteString(ui.TitleStyle.Render("Confirm Commit"))
	s.WriteString("\n\n")
	
	s.WriteString("Branch: ")
	s.WriteString(ui.CommandStyle.Render(getCurrentBranch()))
	s.WriteString("\n")
	s.WriteString("Message: ")
	s.WriteString(ui.SubtitleStyle.Render(m.message))
	s.WriteString("\n\n")
	
	s.WriteString("Proceed with commit? (y/N): ")
	s.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#4A90E2")).Render("> "))
	
	return s.String()
}

func getCurrentBranch() string {
	repo, err := git.PlainOpen(".")
	if err != nil {
		return "unknown"
	}
	
	ref, err := repo.Head()
	if err != nil {
		return "unknown"
	}
	
	return ref.Name().Short()
}

func getGitStatus() (*GitStatus, error) {
	repo, err := git.PlainOpen(".")
	if err != nil {
		return nil, err
	}

	status := &GitStatus{}

	// Get current branch
	ref, err := repo.Head()
	if err != nil {
		// If no commits yet, use default branch name
		status.Branch = "main"
	} else {
		status.Branch = ref.Name().Short()
	}

	// Get remote info
	remotes, err := repo.Remotes()
	if err == nil && len(remotes) > 0 {
		remote := remotes[0]
		status.Remote = fmt.Sprintf("%s/%s", remote.Config().Name, status.Branch)
	}

	// Get working directory status
	worktree, err := repo.Worktree()
	if err != nil {
		return nil, err
	}

	worktreeStatus, err := worktree.Status()
	if err != nil {
		return nil, err
	}

	// Process file status
	for file, fileStatus := range worktreeStatus {
		if fileStatus.Staging != git.Unmodified || fileStatus.Worktree != git.Unmodified {
			status.HasChanges = true
			
			var statusStr string
			if fileStatus.Staging != git.Unmodified {
				// All staged files are "added"
				statusStr = "added"
			} else {
				switch fileStatus.Worktree {
				case git.Added:
					statusStr = "added"
				case git.Modified:
					statusStr = "modified"
				case git.Deleted:
					statusStr = "deleted"
				default:
					statusStr = "unknown"
				}
			}

			status.Files = append(status.Files, FileStatus{
				Status: statusStr,
				Path:   file,
			})
		}
	}

	return status, nil
}

func getStatusIcon(status string) string {
	switch status {
	case "added", "staged":
		return ui.FormatFileStatus("added", "")
	case "modified":
		return ui.FormatFileStatus("modified", "")
	case "deleted":
		return ui.FormatFileStatus("deleted", "")
	default:
		return ui.FormatFileStatus("unknown", "")
	}
}

func executeGitCommit(message string) error {
	// Add all changes
	addCmd := exec.Command("git", "add", ".")
	if err := addCmd.Run(); err != nil {
		return fmt.Errorf("failed to add files: %v", err)
	}

	// Commit changes
	commitCmd := exec.Command("git", "commit", "-m", message)
	if err := commitCmd.Run(); err != nil {
		return fmt.Errorf("failed to commit: %v", err)
	}

	return nil
}