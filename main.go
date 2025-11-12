package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	dir         string
	cursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("129"))
)

func init() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}

	dir = fmt.Sprintf("%s/.tui-notes", homeDir)
}

type model struct {
	newFileInput           textinput.Model
	createFileInputVisible bool
	currentFile            *os.File
	textarea               textarea.Model
	list                   list.Model
	showingList            bool
}

type item struct {
	title, desc string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.title }

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		h, v := 0, 0
		m.list.SetSize(msg.Width-h, msg.Height-v-5) 

	case tea.KeyMsg:
		switch msg.String() {

		case "esc" :
			if m.createFileInputVisible{
				m.createFileInputVisible = false
			}

			if m.currentFile != nil {
				m.textarea.SetValue("")
				m.currentFile = nil
			}

			if m.showingList {
				if m.list.FilterState() == list.Filtering {
					break
				}
				m.showingList = false
			}

			return m, nil
		case "ctrl+d" :
			if m.showingList{
				it, ok := m.list.SelectedItem().(item)
				if ok {
					filePath := filepath.Join(dir, it.title)
					if err := os.Remove(filePath); err != nil {
						log.Fatal(err)
					}
					noteList := listFiles()
					m.list.SetItems(noteList)
				}
			}

		case "ctrl+c", "ctrl+q":
			return m, tea.Quit

		case "ctrl+n":
			m.createFileInputVisible = true
			return m, nil

		case "ctrl+l":
			noteList := listFiles()
			m.list.SetItems(noteList)
			m.showingList = true
			return m, nil

		case "enter":
			if m.currentFile != nil {
				break
			}

			if m.showingList {
				it, ok := m.list.SelectedItem().(item)
				if ok {
					filepath := fmt.Sprintf("%s/%s", dir, it.title)
					content, err := os.ReadFile(filepath)
					if err != nil {
						log.Fatal(err)
						return m, nil
					}
					m.textarea.SetValue(string(content))
					f, err := os.OpenFile(filepath, os.O_RDWR, 0644)
					if err != nil {
						log.Fatal(err)
					}
					m.currentFile = f
					m.showingList = false
				}
				return m, nil
			}

			fileName := m.newFileInput.Value()
			if fileName != "" {
				filePath := fmt.Sprintf("%s/%s.md", dir, fileName)
				if _, err := os.Stat(filePath); err == nil {
					return m, nil
				}

				f, err := os.Create(filePath)
				if err != nil {
					log.Fatal(err)
				}

				m.currentFile = f
				m.createFileInputVisible = false
				m.newFileInput.SetValue("")
			}
			return m, nil

		case "ctrl+s":
			if m.currentFile == nil {
				break
			}

			if err := m.currentFile.Truncate(0); err != nil {
				log.Fatal(err)
				return m, nil
			}

			if _, err := m.currentFile.Seek(0, 0); err != nil {
				log.Fatal(err)
				return m, nil
			}

			if _, err := m.currentFile.WriteString(m.textarea.Value()); err != nil {
				log.Fatal(err)
				return m, nil
			}

			m.currentFile = nil
			m.textarea.SetValue("")
			return m, nil
		}
	}

	if m.createFileInputVisible {
		m.newFileInput, cmd = m.newFileInput.Update(msg)
	}

	if m.currentFile != nil {
		m.textarea, cmd = m.textarea.Update(msg)

		content := m.textarea.Value()
		err := os.WriteFile(m.currentFile.Name(), []byte(content), 0644)
		if err != nil {
			log.Fatal(err)
		}
	}

	if m.showingList {
		m.list, cmd = m.list.Update(msg)
	}
	return m, cmd
}

func (m model) View() string {
	var style = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("16")).
		Background(lipgloss.Color("118")).
		PaddingLeft(1).
		PaddingRight(1)

	welcome := style.Render("Welcome to Tui Notes 📒")
	help := "Ctrl+N: New Note | Ctrl+L: List | Esc: Back | Ctrl+Q: Quit | Ctrl+D: Delete File"
	view := ""

	if m.createFileInputVisible {
		view = m.newFileInput.View()
	}

	if m.currentFile != nil {
		view = m.textarea.View()
	}

	if m.showingList {
		view = m.list.View()
	}

	return fmt.Sprintf("\n%s\n\n%s\n\n%s%s%s", welcome, view, "[ ", help, " ]")
}

func initializeModel() model {
	err := os.MkdirAll(dir, 0750)
	if err != nil {
		log.Fatal(err)
	}

	ti := textinput.New()
	ti.Placeholder = "What will be the file name?"
	ti.Focus()
	ti.CharLimit = 156
	ti.Width = 30
	ti.Cursor.Style = cursorStyle

	ta := textarea.New()
	ta.Placeholder = "Start typing your note..."
	ta.ShowLineNumbers = false
	ta.Focus()

	noteList := listFiles()
	finalList := list.New(noteList, list.NewDefaultDelegate(), 0, 0)
	finalList.Title = "Your Notes 📝"
	finalList.Styles.Title = lipgloss.NewStyle().Foreground(lipgloss.Color("16")).Background(lipgloss.Color("190")).PaddingLeft(1).PaddingRight(1)

	return model{
		textarea:               ta,
		newFileInput:           ti,
		createFileInputVisible: false,
		list:                   finalList,
	}
}

func main() {
	p := tea.NewProgram(initializeModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}

func listFiles() []list.Item {
	items := make([]list.Item, 0)

	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Fatal(err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		modTime := info.ModTime().Format("2006-01-02 15:04")

		items = append(items, item{
			title: entry.Name(),
			desc:  fmt.Sprintf("Last modified: %s", modTime),
		})
	}

	return items
}
