package main

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	gloss "github.com/charmbracelet/lipgloss"
)

var titleStyle = gloss.NewStyle().
	Bold(true).
	Foreground(gloss.Color("#00FF00"))

type addPlantModel struct {
	plants        []Plant
	newPlantInput textinput.Model
	width, height int
}

func newAddPlantModel(plants []Plant) tea.Model {
	newPlantInput := textinput.New()
	newPlantInput.Focus()

	return addPlantModel{plants: plants, newPlantInput: newPlantInput}
}

func (m addPlantModel) Init() tea.Cmd {
	return nil
}

func (m addPlantModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if m.newPlantInput.Value() != "" {
				m.plants = append(m.plants, Plant{Name: m.newPlantInput.Value()})
			}

			return m.goToListPage()

		case "esc":
			return m.goToListPage()
		}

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

func (m addPlantModel) View() string {
	return gloss.JoinVertical(gloss.Left, []string{
		titleStyle.Render("🪴 Add new plant"),
		m.newPlantInputView(),
		"Esc: Main Page // ^C: Quit",
	}...)
}

func (m addPlantModel) newPlantInputView() string {
	var b strings.Builder

	b.WriteString("Add new plant\n")
	b.WriteString(m.newPlantInput.View())

	return m.inputStyle().Render(b.String())
}

func (m addPlantModel) inputStyle() gloss.Style {
	return gloss.NewStyle().
		Padding(1, 1, 1, 1).
		Width(m.width - 4).
		Border(gloss.RoundedBorder()).
		BorderForeground(gloss.Color("#00FF00"))
}

func (m addPlantModel) goToListPage() (tea.Model, tea.Cmd) {
	newAppModel := newAppModel()
	newAppModel.plants = m.plants

	return newAppModel, func() tea.Msg {
		return tea.WindowSizeMsg{Width: m.width, Height: m.height}
	}
}
