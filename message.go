package main

import (
	"encoding/json"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

type plantsLoadedMsg struct{ plants []Plant }

func loadPlants() tea.Msg {
	f, err := os.DirFS(".").Open("plants.json")
	if err != nil {
		return nil
	}
	defer f.Close()

	var plants []Plant
	if err := json.NewDecoder(f).Decode(&plants); err != nil {
		return nil
	}

	return plantsLoadedMsg{plants: plants}
}
