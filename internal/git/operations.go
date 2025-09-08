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

type ModeSelectionModel struct {
	status     *GitStatus
	autoMode   bool
	confirmed  bool
}

type FileSelectionModel struct {
	files          []FileStatus
	selectedFiles  []bool   // Checkboxy dla manual mode
	cursor         int      // Pozycja kursora w liście plików
	confirmed      bool
	err            error
}

type CommitModel struct {
	message    []string  // Zmienione na slice stringów dla textarea
	cursor     int       // Pozycja kursora w linii
	line       int       // Aktualna linia
	confirming bool
	confirmed  bool
	selectedButton int   // 0 = Commit, 1 = Cancel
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
	
	// Mniejszy odstęp między branchem a listą
	fmt.Println()

	if !status.HasChanges {
		ui.ShowSuccess("All changes saved to repository")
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

	// Uruchom pierwszy widok - wybór trybu
	modeModel := ModeSelectionModel{
		status: status,
	}
	
	p := tea.NewProgram(modeModel, tea.WithAltScreen())
	model, err := p.Run()
	if err != nil {
		ui.ShowError(fmt.Sprintf("Failed to run mode selection: %v", err))
		return
	}

	modeModel = model.(ModeSelectionModel)
	if !modeModel.confirmed {
		ui.ShowWarning("Commit cancelled")
		return
	}

	// Dodaj pliki zgodnie z wybranym trybem
	if modeModel.autoMode {
		// Auto mode - dodaj wszystkie pliki
		if err := executeGitAddAll(); err != nil {
			ui.ShowError(fmt.Sprintf("Failed to add files: %v", err))
			return
		}
	} else {
		// Manual mode - wybierz pliki
		selectedFiles := make([]bool, len(status.Files))
		fileModel := FileSelectionModel{
			files: status.Files,
			selectedFiles: selectedFiles,
		}
		
		p2 := tea.NewProgram(fileModel, tea.WithAltScreen())
		model2, err := p2.Run()
		if err != nil {
			ui.ShowError(fmt.Sprintf("Failed to run file selection: %v", err))
			return
		}

		fileModel = model2.(FileSelectionModel)
		if !fileModel.confirmed {
			ui.ShowWarning("Commit cancelled")
			return
		}

		// Dodaj tylko zaznaczone pliki
		for i, file := range status.Files {
			if fileModel.selectedFiles[i] {
				if err := executeGitAddFile(file.Path); err != nil {
					ui.ShowError(fmt.Sprintf("Failed to add file %s: %v", file.Path, err))
					return
				}
			}
		}
	}
	
	// Przejdź do textarea
	p3 := tea.NewProgram(CommitModel{}, tea.WithAltScreen())
	model3, err := p3.Run()
	if err != nil {
		ui.ShowError(fmt.Sprintf("Failed to run commit form: %v", err))
		return
	}

	commitModel := model3.(CommitModel)
	if !commitModel.confirmed {
		ui.ShowWarning("Commit cancelled")
		return
	}

	// Execute git commands
	message := strings.Join(commitModel.message, "\n")
	if err := executeGitCommit(message); err != nil {
		ui.ShowError(fmt.Sprintf("Failed to commit: %v", err))
		return
	}

	// Wyświetl sukces z wiadomością commit
	fmt.Println()
	fmt.Print(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#27AE60")).
		Bold(true).
		Render("✓ Successfully saved changes on branch: "))
	fmt.Print(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#4A90E2")).
		Render(getCurrentBranch()))
	fmt.Print(" with message:")
	fmt.Println()
	for _, line := range commitModel.message {
		if strings.TrimSpace(line) != "" {
			fmt.Println(lipgloss.NewStyle().
				Foreground(lipgloss.Color("#9B59B6")).
				Render(line))
		}
	}
}

// ModeSelectionModel methods for bubbletea
func (m ModeSelectionModel) Init() tea.Cmd {
	return nil
}

func (m ModeSelectionModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "enter":
			m.autoMode = true
			m.confirmed = true
			return m, tea.Quit
		case "m", "M":
			m.autoMode = false
			m.confirmed = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m ModeSelectionModel) View() string {
	s := strings.Builder{}
	
	// Header podobny do git.status
	s.WriteString(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#4A90E2")).
		Bold(true).
		Margin(0, 0, 0, 0).
		Render("RevioCLI Git manager"))
	s.WriteString("\n")
	s.WriteString(ui.SubtitleStyle.Foreground(lipgloss.Color("#9B59B6")).Render("Save changes to your git repository"))
	s.WriteString("\n\n")
	
	// Znacznik kroku
	s.WriteString(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#27AE60")).
		Bold(true).
		Render("Step 1/4: Select Mode"))
	s.WriteString("\n\n")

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
	s.WriteString(fmt.Sprintf("Current directory: %s\n", ui.CommandStyle.Render(currentDir)))
	s.WriteString(fmt.Sprintf("Status on branch: %s\n", ui.CommandStyle.Render(m.status.Branch)))
	if m.status.Remote != "" {
		s.WriteString(fmt.Sprintf("Remote: %s\n", ui.SubtitleStyle.Render(m.status.Remote)))
	}
	
	// Mniejszy odstęp między branchem a listą
	s.WriteString("\n")

	// Show file changes using table (bez STAGE - jak wcześniej)
	var rows [][]string

	for _, file := range m.status.Files {
		rows = append(rows, []string{file.Status, file.Path})
	}

	// Render table manually
	if len(rows) == 0 {
		s.WriteString(ui.DescriptionStyle.Render("No data to display"))
		return s.String()
	}

	// Style kolumn z paddingami (2 kolumny - STATUS i FILE)
	statusStyle := lipgloss.NewStyle().
		Width(15).
		Align(lipgloss.Left).
		PaddingLeft(2)
	
	fileStyle := lipgloss.NewStyle().
		Width(40).
		Align(lipgloss.Left).
		Foreground(lipgloss.Color("#CCCCCC"))

	// Nagłówki - pogrubione i białe
	header := lipgloss.JoinHorizontal(
		lipgloss.Top,
		statusStyle.Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Render("STATUS"),
		fileStyle.Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Render("FILE"),
	)

	// Linia podkreślenia pod nagłówkami - biały kolor
	headerUnderlineStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF"))
	
	underline := lipgloss.JoinHorizontal(
		lipgloss.Top,
		headerUnderlineStyle.Render("───────────────"),
		headerUnderlineStyle.Render("────────────────────────────────────────"),
	)

	// Style dla podkreśleń pod wierszami - szary kolor
	rowUnderlineStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#666666"))

	// Render wierszy
	var body string
	for _, row := range rows {
		status := row[0]
		file := row[1]
		
		rowContent := lipgloss.JoinHorizontal(
			lipgloss.Top,
			statusStyle.Render(ui.FormatFileStatus(status, "")),
			fileStyle.Render(file),
		)
		
		// Podkreślenie pod każdą linią - szary kolor
		rowUnderline := lipgloss.JoinHorizontal(
			lipgloss.Top,
			rowUnderlineStyle.Render("───────────────"),
			rowUnderlineStyle.Render("────────────────────────────────────────"),
		)
		
		body += rowContent + "\n" + rowUnderline + "\n"
	}

	// Wyświetlenie tabeli
	table := header + "\n" + underline + "\n" + body
	s.WriteString(table)
	
	// Wybór trybu - Enter dla auto, m dla manual
	s.WriteString("\n")
	s.WriteString(ui.DescriptionStyle.Render("Press Enter for auto-save (goes to step 3) or 'm' for manual file selection (goes to step 2)"))
	
	return s.String()
}

// FileSelectionModel methods for bubbletea
func (m FileSelectionModel) Init() tea.Cmd {
	return nil
}

func (m FileSelectionModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "up":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down":
			if m.cursor < len(m.files)-1 {
				m.cursor++
			}
		case " ":
			// Toggle checkbox tylko dla unstaged files
			if len(m.selectedFiles) > m.cursor {
				// Sprawdź czy plik jest staged
				isStaged := false
				stagedFiles, err := getStagedFiles()
				if err == nil {
					for _, stagedFile := range stagedFiles {
						if stagedFile == m.files[m.cursor].Path {
							isStaged = true
							break
						}
					}
				}
				
				// Toggle tylko jeśli plik nie jest staged
				if !isStaged {
					m.selectedFiles[m.cursor] = !m.selectedFiles[m.cursor]
				}
			}
		case "enter":
			m.confirmed = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m FileSelectionModel) View() string {
	s := strings.Builder{}
	
	// Znacznik kroku
	s.WriteString(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#27AE60")).
		Bold(true).
		Render("Step 2/4: File Selection"))
	s.WriteString("\n\n")
	
	// Pobierz staged files
	stagedFiles, err := getStagedFiles()
	if err != nil {
		stagedFiles = []string{}
	}
	
	// Style kolumn z paddingami (4 kolumny: CHECKBOX + STATUS + STAGE + FILE)
	checkboxStyle := lipgloss.NewStyle().
		Width(5).
		Align(lipgloss.Left).
		PaddingLeft(1)
	
	statusStyle := lipgloss.NewStyle().
		Width(12).
		Align(lipgloss.Left).
		PaddingLeft(2)
	
	stageStyle := lipgloss.NewStyle().
		Width(12).
		Align(lipgloss.Left).
		PaddingLeft(2)
	
	fileStyle := lipgloss.NewStyle().
		Width(35).
		Align(lipgloss.Left).
		Foreground(lipgloss.Color("#CCCCCC"))
	
	// Nagłówki - pogrubione i białe
	header := lipgloss.JoinHorizontal(
		lipgloss.Top,
		checkboxStyle.Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Render(""),
		statusStyle.Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Render("STATUS"),
		stageStyle.Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Render("STAGE"),
		fileStyle.Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Render("FILE"),
	)
	
	// Linia podkreślenia pod nagłówkami - biały kolor
	headerUnderlineStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF"))
	
	underline := lipgloss.JoinHorizontal(
		lipgloss.Top,
		headerUnderlineStyle.Render("─────"),
		headerUnderlineStyle.Render("────────────"),
		headerUnderlineStyle.Render("────────────"),
		headerUnderlineStyle.Render("───────────────────────────────────"),
	)
	
	// Style dla podkreśleń pod wierszami - szary kolor
	rowUnderlineStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#666666"))
	
	s.WriteString(header + "\n" + underline + "\n")
	
	// Wyświetl listę plików z checkboxami
	for i, file := range m.files {
		// Sprawdź czy plik jest staged
		isStaged := false
		for _, stagedFile := range stagedFiles {
			if stagedFile == file.Path {
				isStaged = true
				break
			}
		}
		
		var checkbox string
		if isStaged {
			checkbox = "✓" // Ikonka dla staged files
		} else {
			checkbox = "☐" // Checkbox dla unstaged files
			if len(m.selectedFiles) > i && m.selectedFiles[i] {
				checkbox = "☑"
			}
		}
		
		cursor := " "
		if i == m.cursor {
			cursor = ">"
		}
		
		// Wyświetl status + staged/unstaged w osobnych kolumnach
		var stageStatus string
		if isStaged {
			stageStatus = "staged"
		} else {
			stageStatus = "unstaged"
		}
		
		// Użyj podobnego formatowania jak w ShowTable z 4 kolumnami
		rowContent := lipgloss.JoinHorizontal(
			lipgloss.Top,
			checkboxStyle.Render(fmt.Sprintf("%s %s", cursor, checkbox)),
			statusStyle.Render(ui.FormatFileStatus(file.Status, "")),
			stageStyle.Render(ui.FormatFileStatus(stageStatus, "")),
			fileStyle.Render(file.Path),
		)
		
		// Podkreślenie pod każdą linią - szary kolor
		rowUnderline := lipgloss.JoinHorizontal(
			lipgloss.Top,
			rowUnderlineStyle.Render("─────"),
			rowUnderlineStyle.Render("────────────"),
			rowUnderlineStyle.Render("────────────"),
			rowUnderlineStyle.Render("───────────────────────────────────"),
		)
		
		s.WriteString(rowContent + "\n" + rowUnderline + "\n")
	}
	
	s.WriteString("\n")
	s.WriteString(ui.DescriptionStyle.Render("Space to toggle, Enter to go to next step, Esc to cancel"))
	
	return s.String()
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
			case "left":
				if m.selectedButton > 0 {
					m.selectedButton--
				}
			case "right":
				if m.selectedButton < 1 {
					m.selectedButton++
				}
			case "enter":
				if m.selectedButton == 0 {
					m.confirmed = true
					return m, tea.Quit
				} else {
					return m, tea.Quit
				}
			case "esc":
				return m, tea.Quit
			}
		} else {
			// Inicjalizuj pustą linię jeśli nie ma żadnych linii
			if len(m.message) == 0 {
				m.message = []string{""}
				m.line = 0
				m.cursor = 0
			}
			
			switch msg.String() {
			case "ctrl+c", "esc":
				return m, tea.Quit
			case "enter":
				// Sprawdź czy jest jakikolwiek tekst
				hasText := false
				for _, line := range m.message {
					if strings.TrimSpace(line) != "" {
						hasText = true
						break
					}
				}
				if hasText {
					m.confirming = true
					return m, nil
				}
			case "up":
				if m.line > 0 {
					m.line--
					if m.cursor > len(m.message[m.line]) {
						m.cursor = len(m.message[m.line])
					}
				}
			case "down":
				if m.line < len(m.message)-1 {
					m.line++
					if m.cursor > len(m.message[m.line]) {
						m.cursor = len(m.message[m.line])
					}
				}
			case "left":
				if m.cursor > 0 {
					m.cursor--
				}
			case "right":
				if m.cursor < len(m.message[m.line]) {
					m.cursor++
				}
			case "backspace":
				if m.cursor > 0 {
					// Usuń znak przed kursorem
					m.message[m.line] = m.message[m.line][:m.cursor-1] + m.message[m.line][m.cursor:]
					m.cursor--
				} else if m.line > 0 {
					// Przenieś do poprzedniej linii
					prevLineLen := len(m.message[m.line-1])
					m.message[m.line-1] += m.message[m.line]
					m.message = append(m.message[:m.line], m.message[m.line+1:]...)
					m.line--
					m.cursor = prevLineLen
				}
			case "ctrl+n":
				// Nowa linia
				newLine := m.message[m.line][m.cursor:]
				m.message[m.line] = m.message[m.line][:m.cursor]
				m.message = append(m.message[:m.line+1], append([]string{newLine}, m.message[m.line+1:]...)...)
				m.line++
				m.cursor = 0
			default:
				if len(msg.String()) == 1 {
					// Wstaw znak na pozycji kursora
					m.message[m.line] = m.message[m.line][:m.cursor] + msg.String() + m.message[m.line][m.cursor:]
					m.cursor++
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
	
	// Znacznik kroku
	s.WriteString(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#27AE60")).
		Bold(true).
		Render("Step 3/4: Commit Message"))
	s.WriteString("\n\n")
	
	s.WriteString("Enter your commit message:\n")
	s.WriteString("\n")
	
	// Wyświetl textarea
	for i, line := range m.message {
		lineNum := fmt.Sprintf("%2d ", i+1)
		s.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#666666")).Render(lineNum))
		
		if i == m.line {
			// Aktualna linia z kursorem
			beforeCursor := line[:m.cursor]
			afterCursor := line[m.cursor:]
			cursorChar := "|"
			
			s.WriteString(beforeCursor)
			s.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#9B59B6")).Render(cursorChar))
			s.WriteString(afterCursor)
		} else {
			s.WriteString(line)
		}
		s.WriteString("\n")
	}
	
	// Jeśli nie ma żadnych linii, pokaż pustą linię
	if len(m.message) == 0 {
		s.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#666666")).Render(" 1 "))
		s.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("#9B59B6")).Render("|"))
		s.WriteString("\n")
	}
	
	s.WriteString("\n")
	s.WriteString(ui.DescriptionStyle.Render("Ctrl+N for new line, Enter to continue, Esc to cancel"))
	
	return s.String()
}

func (m CommitModel) confirmView() string {
	s := strings.Builder{}
	
	// Znacznik kroku
	s.WriteString(lipgloss.NewStyle().
		Foreground(lipgloss.Color("#27AE60")).
		Bold(true).
		Render("Step 4/4: Confirm Commit"))
	s.WriteString("\n\n")
	
	s.WriteString("Branch: ")
	s.WriteString(ui.CommandStyle.Render(getCurrentBranch()))
	s.WriteString("\n\n") // Większy odstęp między branchem a listą plików
	
	s.WriteString("Files to be committed:\n")
	
	// Pobierz staged files i ich statusy
	stagedFiles, err := getStagedFiles()
	if err == nil && len(stagedFiles) > 0 {
		// Pobierz status wszystkich plików żeby znaleźć ich normalne statusy
		status, err := getGitStatus()
		if err == nil {
			for _, stagedFile := range stagedFiles {
				// Znajdź normalny status tego pliku
				var normalStatus string
				for _, file := range status.Files {
					if file.Path == stagedFile {
						normalStatus = file.Status
						break
					}
				}
				
				// Wyświetl tylko normalny status + nazwę pliku (bez STAGE)
				s.WriteString(fmt.Sprintf("  %s %s\n", 
					ui.FormatFileStatus(normalStatus, ""), 
					stagedFile))
			}
		}
	} else {
		s.WriteString("  No files staged for commit\n")
	}
	
	s.WriteString("\n")
	s.WriteString("Message:\n")
	
	// Wyświetl wieloliniową wiadomość bez numeracji
	for _, line := range m.message {
		if strings.TrimSpace(line) != "" {
			s.WriteString(ui.SubtitleStyle.Render(line))
			s.WriteString("\n")
		}
	}
	
	s.WriteString("\n\n") // Większy odstęp między przyciskami a headerem
	
	// Przycisk zamiast tak/nie
	buttonStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(lipgloss.Color("#95A5A6")).
		Padding(0, 2).
		Margin(0, 1)
	
	buttonSelectedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(lipgloss.Color("#9B59B6")).
		Padding(0, 2).
		Margin(0, 1)
	
	cancelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(lipgloss.Color("#95A5A6")).
		Padding(0, 2).
		Margin(0, 1)
	
	cancelSelectedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(lipgloss.Color("#9B59B6")).
		Padding(0, 2).
		Margin(0, 1)
	
	s.WriteString("Proceed with commit?\n")
	
	if m.selectedButton == 0 {
		s.WriteString(buttonSelectedStyle.Render("✓ Commit"))
	} else {
		s.WriteString(buttonStyle.Render("✓ Commit"))
	}
	
	if m.selectedButton == 1 {
		s.WriteString(cancelSelectedStyle.Render("✗ Cancel"))
	} else {
		s.WriteString(cancelStyle.Render("✗ Cancel"))
	}
	s.WriteString("\n")
	s.WriteString(ui.DescriptionStyle.Render("Use arrow keys to navigate"))
	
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

func getStagedFiles() ([]string, error) {
	repo, err := git.PlainOpen(".")
	if err != nil {
		return nil, err
	}
	
	worktree, err := repo.Worktree()
	if err != nil {
		return nil, err
	}
	
	status, err := worktree.Status()
	if err != nil {
		return nil, err
	}
	
	var stagedFiles []string
	for file, fileStatus := range status {
		// Sprawdź czy plik jest staged (ma zmiany w index)
		// Tylko pliki które są rzeczywiście staged, nie untracked
		if fileStatus.Staging == git.Added || fileStatus.Staging == git.Modified || fileStatus.Staging == git.Deleted {
			stagedFiles = append(stagedFiles, file)
		}
	}
	
	return stagedFiles, nil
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
				case git.Untracked:
					statusStr = "added"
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

func executeGitAddAll() error {
	// Add all files
	cmd := exec.Command("git", "add", ".")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to add files: %v", err)
	}
	return nil
}

func executeGitAddFile(filePath string) error {
	// Add specific file
	cmd := exec.Command("git", "add", filePath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to add file: %v", err)
	}
	return nil
}

func executeGitCommit(message string) error {
	// Commit changes
	commitCmd := exec.Command("git", "commit", "-m", message)
	if err := commitCmd.Run(); err != nil {
		return fmt.Errorf("failed to commit: %v", err)
	}

	return nil
}