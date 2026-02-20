package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	gloss "github.com/charmbracelet/lipgloss"
)

type appModel struct {
	plants        []Plant
	selectedPlant int
	width, height int
	newPlantInput textinput.Model
}

func newAppModel() appModel {
	return appModel{newPlantInput: textinput.New()}
}

func (m appModel) Init() tea.Cmd {
	return loadPlants
}

func (m appModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up":
			if m.selectedPlant > 0 {
				m.selectedPlant--
			}

		case "down":
			if m.selectedPlant < len(m.plants)-1 {
				m.selectedPlant++
			}

		case "enter":
			if len(m.plants) > 0 {
				m.plants[m.selectedPlant].Water()
			}

		case "ctrl+s":
			return m, func() tea.Msg {
				if f, err := os.Create("./plants.json"); err == nil {
					json.NewEncoder(f).Encode(&m.plants)
				}

				return nil
			}

		case "ctrl+c":
			return m, tea.Quit

		case "ctrl+n":
			return newAddPlantModel(m.plants), func() tea.Msg {
				return tea.WindowSizeMsg{
					Width:  m.width,
					Height: m.height,
				}
			}
		}

	case plantsLoadedMsg:
		m.plants = msg.plants

		return m, nil

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height

		return m, nil
	}

	var cmd tea.Cmd
	if m.newPlantInput, cmd = m.newPlantInput.Update(msg); cmd != nil {
		return m, cmd
	}

	return m, nil
}

func (m appModel) View() string {
	var uiElements []string

	for i, p := range m.plants {
		uiElements = append(uiElements, m.plantView(i, p))
	}

	uiElements = append(uiElements, "^N: New // ^S: save // ^C: exit")

	return gloss.JoinVertical(gloss.Left, uiElements...)
}

func (m appModel) plantView(index int, p Plant) string {
	plantText := m.plantText(index, p)

	if index == m.selectedPlant {
		return m.boxStyleSelected().Render(plantText)
	}

	return m.boxStyle().Render(plantText)
}

func (m appModel) plantText(index int, p Plant) string {
	tpl := "%s\n%s"

	if index == m.selectedPlant {
		tpl = "🪴 %s\n%s"
	}

	return fmt.Sprintf(tpl, p.Name, m.plantLastWatered(p))
}

func (m appModel) plantLastWatered(p Plant) string {
	switch d, ok := p.DaysSinceLastWatered(); {
	case !ok:
		return "NOT YET WATERED"

	case d <= 0:
		return "Last watered today"

	default:
		return fmt.Sprintf("Last watered %d days ago", d)
	}
}

func (m appModel) boxStyle() gloss.Style {
	return gloss.NewStyle().
		Width(m.width-4).
		Border(gloss.RoundedBorder()).
		BorderForeground(gloss.Color("#FFFFFF")).
		Padding(0, 1, 0, 1).
		Foreground(gloss.Color("#FFFFFF"))
}

func (m appModel) boxStyleSelected() gloss.Style {
	return m.boxStyle().
		BorderForeground(gloss.Color("#00FF00")).
		Bold(true)
}
