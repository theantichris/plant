package main

import tea "github.com/charmbracelet/bubbletea"

func main() {
	tea.NewProgram(
		newAppModel(),
		tea.WithAltScreen(),
	).Run()
}
