package ui

import tea "github.com/charmbracelet/bubbletea"

type Command interface {
	Execute(m Model) (Model, tea.Cmd)
}

var bindings = map[string]Command{
	"q":      quit{},
	"ctrl+c": quit{},
	"j":      moveDown{},
	"down":   moveDown{},
	"k":      moveUp{},
	"up":     moveUp{},
	"gg":     goTop{},
	"G":      goBottom{},
	"l":      enter{},
	"right":  enter{},
	"enter":  enter{},
	"h":      back{},
	"left":   back{},
}

type quit struct{}

func (quit) Execute(m Model) (Model, tea.Cmd) {
	return m, tea.Quit
}

type moveDown struct{}

func (moveDown) Execute(m Model) (Model, tea.Cmd) {
	m.cursor = min(m.cursor+1, m.lastIndex())
	return m, nil
}

type moveUp struct{}

func (moveUp) Execute(m Model) (Model, tea.Cmd) {
	m.cursor = max(m.cursor-1, 0)
	return m, nil
}

type goTop struct{}

func (goTop) Execute(m Model) (Model, tea.Cmd) {
	m.cursor = 0
	return m, nil
}

type goBottom struct{}

func (goBottom) Execute(m Model) (Model, tea.Cmd) {
	m.cursor = m.lastIndex()
	return m, nil
}

type enter struct{}

func (enter) Execute(m Model) (Model, tea.Cmd) {
	return m.enter(), nil
}

type back struct{}

func (back) Execute(m Model) (Model, tea.Cmd) {
	return m.back(), nil
}
