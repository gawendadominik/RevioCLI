package ui

import (
	"fmt"
	"github.com/charmbracelet/lipgloss"
)

var (
	// Color scheme - blue and purple theme
	primaryColor   = lipgloss.Color("#4A90E2")   // Blue
	secondaryColor = lipgloss.Color("#9B59B6")  // Purple
	successColor   = lipgloss.Color("#27AE60")  // Green
	warningColor   = lipgloss.Color("#F39C12")  // Yellow
	errorColor     = lipgloss.Color("#E74C3C")   // Red
	textColor      = lipgloss.Color("#2C3E50")  // Dark gray
	lightTextColor = lipgloss.Color("#7F8C8D")  // Light gray

	// Styles
	titleStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true).
			Margin(1, 0)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(secondaryColor).
			Margin(0, 0, 1, 0)

	commandStyle = lipgloss.NewStyle().
			Foreground(primaryColor).
			Bold(true)

	descriptionStyle = lipgloss.NewStyle().
			Foreground(lightTextColor)

	successStyle = lipgloss.NewStyle().
			Foreground(successColor).
			Bold(true)

	warningStyle = lipgloss.NewStyle().
			Foreground(warningColor).
			Bold(true)

	errorStyle = lipgloss.NewStyle().
			Foreground(errorColor).
			Bold(true)

	// Export styles for external use
	CommandStyle = commandStyle
	SubtitleStyle = subtitleStyle
	TitleStyle = titleStyle
	DescriptionStyle = descriptionStyle
)

func ShowBanner(version string) {
	banner := createBanner()
	fmt.Println(titleStyle.Render(banner))
	fmt.Println(subtitleStyle.Render(fmt.Sprintf("Version: %s", version)))
	fmt.Println()
}

func ShowCommands() {
	commands := []struct {
		command     string
		description string
	}{
		{"git.status", "Show Git repository status"},
		{"git.save", "Save changes with interactive commit"},
		{"v", "Show version"},
	}

	fmt.Println(titleStyle.Render("Available Commands:"))
	fmt.Println()

	for _, cmd := range commands {
		fmt.Printf("  %s  %s\n",
			commandStyle.Render(cmd.command),
			descriptionStyle.Render(cmd.description),
		)
	}
	fmt.Println()
}

func ShowSuccess(message string) {
	fmt.Println(successStyle.Render(fmt.Sprintf("✓ %s", message)))
}

func ShowWarning(message string) {
	fmt.Println(warningStyle.Render(fmt.Sprintf("⚠ %s", message)))
}

func ShowError(message string) {
	fmt.Println(errorStyle.Render(fmt.Sprintf("✗ %s", message)))
}

func ShowBox(title, content string) {
	fmt.Println(titleStyle.Render(title))
	fmt.Println()
	fmt.Println(content)
	fmt.Println()
}

func ShowTable(headers []string, rows [][]string) {
	if len(rows) == 0 {
		fmt.Println(descriptionStyle.Render("No data to display"))
		return
	}

	// Style kolumn z paddingami
	statusStyle := lipgloss.NewStyle().
		Width(15). // Zwiększona szerokość żeby zmieścić 2 spacje + tekst
		Align(lipgloss.Left).
		PaddingLeft(2) // 2 spacje od lewej
	
	fileStyle := lipgloss.NewStyle().
		Width(40).
		Align(lipgloss.Left).
		Foreground(lipgloss.Color("#CCCCCC")) // Delikatnie przyciemniony kolor dla plików

	// Nagłówki - pogrubione i białe
	header := lipgloss.JoinHorizontal(
		lipgloss.Top,
		statusStyle.Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Render("STATUS"),
		fileStyle.Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Render("FILE"),
	)

	// Linia podkreślenia pod nagłówkami - biały kolor, pełna szerokość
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
		
		// Wyrównaj wszystkie napisy z plikami - usuń spację przed filename
		// Wszystkie pliki będą zaczynać się w tym samym miejscu
		
		rowContent := lipgloss.JoinHorizontal(
			lipgloss.Top,
			statusStyle.Render(FormatFileStatus(status, "")),
			fileStyle.Render(file),
		)
		
		// Podkreślenie pod każdą linią - szary kolor, pełna szerokość
		rowUnderline := lipgloss.JoinHorizontal(
			lipgloss.Top,
			rowUnderlineStyle.Render("───────────────"),
			rowUnderlineStyle.Render("────────────────────────────────────────"),
		)
		
		body += rowContent + "\n" + rowUnderline + "\n"
	}

	// Wyświetlenie tabeli
	table := header + "\n" + underline + "\n" + body
	fmt.Println(table)
}

func FormatFileStatus(status, filename string) string {
	var colorCode string

	switch status {
	case "added":
		colorCode = "\033[32m" // Green
	case "modified":
		colorCode = "\033[33m" // Yellow/Orange
	case "deleted":
		colorCode = "\033[31m" // Red
	default:
		colorCode = "\033[37m" // White/Gray
	}

	// No padding - just return the status as is
	return fmt.Sprintf("%s%s\033[0m", colorCode, status)
}

func createBanner() string {
	return `
    ██████╗ ███████╗██╗   ██╗██╗ ██████╗  ██████╗██╗     ██╗ 
    ██╔══██╗██╔════╝██║   ██║██║██╔═══██╗██╔════╝██║     ██║ 
    ██████╔╝█████╗  ██║   ██║██║██║   ██║██║     ██║     ██║ 
    ██╔══██╗██╔══╝  ╚██╗ ██╔╝██║██║   ██║██║     ██║     ██║ 
    ██║  ██║███████╗ ╚████╔╝ ██║╚██████╔╝╚██████╗███████╗██║ 
    ╚═╝  ╚═╝╚══════╝  ╚═══╝  ╚═╝ ╚═════╝  ╚═════╝╚══════╝╚═╝ 
                                                              
              Interactive Git CLI Tool`
}