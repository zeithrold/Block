package cli

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"
	"github.com/zeithrold/block/internal/engine"
)

func newContentEditCommand(kind engine.ContentKind) *cobra.Command {
	var game string
	label := "mods"
	if kind == engine.ResourcePacks {
		label = "resource packs"
	}
	cmd := &cobra.Command{
		Use: "edit", Short: "Edit " + label + " interactively", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !interactive(cmd) {
				return fmt.Errorf("editing %s requires an interactive terminal", label)
			}
			workspace, err := currentEngine()
			if err != nil {
				return err
			}
			defer workspace.Close()
			list, err := workspace.ListContent(game, kind)
			if err != nil {
				return err
			}
			if len(list.Entries) == 0 {
				_, err := fmt.Fprintf(cmd.OutOrStdout(), "No %s found.\n", label)
				return err
			}
			model := newContentEditor(kind, list)
			final, err := tea.NewProgram(model, tea.WithContext(cmd.Context()), tea.WithInput(cmd.InOrStdin()), tea.WithOutput(cmd.ErrOrStderr())).Run()
			if err != nil {
				return err
			}
			result, ok := final.(*contentEditor)
			if !ok {
				return errors.New("content editor returned an unexpected result")
			}
			if !result.saved {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), "No changes saved.")
				return err
			}
			if kind == engine.ResourcePacks {
				err = workspace.ApplyResourcePackOrder(cmd.Context(), game, list.GameDir, model.initialOrder, result.resourceOrder())
			} else {
				err = workspace.ApplyModEdits(cmd.Context(), game, list.GameDir, result.modEdits())
			}
			if err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Saved %s in %s.\n", label, terminalCell(result.scope))
			return err
		},
	}
	cmd.Flags().StringVar(&game, "game", "", "Local game name (required in isolated mode)")
	return cmd
}

type contentEditItem struct {
	file, label, status string
	mods                []string
	enabled, initial    bool
	problem             bool
}

type contentEditor struct {
	items          []contentEditItem
	initialOrder   []string
	scope          string
	search         textinput.Model
	resourcePacks  bool
	filter, cursor int
	reviewCursor   int
	width, height  int
	review, saved  bool
}

func newContentEditor(kind engine.ContentKind, list engine.ContentList) *contentEditor {
	m := &contentEditor{scope: list.GameDir, resourcePacks: kind == engine.ResourcePacks, width: 80, height: 24, search: textinput.New()}
	m.search.Prompt = "/ "
	m.search.CharLimit = 200
	if list.Shared {
		m.scope += " (shared directory)"
	}
	byFile := make(map[string]int)
	for _, entry := range list.Entries {
		if m.resourcePacks {
			pack := entry.ResourcePack
			item := contentEditItem{file: entry.Name, label: entry.Name, status: pack.Compatibility, enabled: pack.Priority > 0, initial: pack.Priority > 0}
			if entry.Directory {
				item.label += "/"
			}
			m.items = append(m.items, item)
			continue
		}
		index, found := byFile[entry.Name]
		if !found {
			index = len(m.items)
			byFile[entry.Name] = index
			m.items = append(m.items, contentEditItem{file: entry.Name, label: entry.Mod.Name, enabled: !entry.Disabled, initial: !entry.Disabled})
		}
		item := &m.items[index]
		label := entry.Mod.Name
		if entry.Mod.ID != "" {
			label += " (" + entry.Mod.ID + ")"
		}
		item.mods = append(item.mods, label)
		if entry.Mod.Status != "Present" && entry.Mod.Status != "Disabled" {
			item.problem = true
			if item.status == "" {
				item.status = entry.Mod.Status
			}
		}
	}
	m.initialOrder = m.resourceOrder()
	return m
}

func (m *contentEditor) Init() tea.Cmd { return nil }

func (m *contentEditor) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch event := message.(type) {
	case tea.WindowSizeMsg:
		if event.Width > 0 && event.Height > 0 {
			m.width, m.height = event.Width, event.Height
			m.search.SetWidth(max(4, m.width-4))
		}
	case tea.KeyPressMsg:
		key := event.String()
		if key == "ctrl+c" {
			return m, tea.Quit
		}
		if m.search.Focused() {
			if key == "enter" || key == "esc" {
				if key == "esc" {
					m.search.Reset()
					m.cursor = 0
				}
				m.search.Blur()
				return m, nil
			}
			return m.updateSearch(message)
		}
		if m.review {
			return m, m.reviewKey(key)
		}
		return m, m.editKey(key)
	default:
		if m.search.Focused() {
			return m.updateSearch(message)
		}
	}
	return m, nil
}

func (m *contentEditor) updateSearch(message tea.Msg) (tea.Model, tea.Cmd) {
	old := m.search.Value()
	var cmd tea.Cmd
	m.search, cmd = m.search.Update(message)
	if old != m.search.Value() {
		m.cursor = 0
	}
	return m, cmd
}

func (m *contentEditor) reviewKey(key string) tea.Cmd {
	switch key {
	case "enter":
		m.saved = true
		return tea.Quit
	case "esc":
		m.review = false
	case "up", "k":
		m.reviewCursor = max(0, m.reviewCursor-1)
	case "down", "j":
		m.reviewCursor = min(m.reviewCursor+1, max(0, len(m.previewLines())-m.visibleHeight()))
	}
	return nil
}

func (m *contentEditor) editKey(key string) tea.Cmd {
	visible := m.visibleItems()
	switch key {
	case "esc":
		return tea.Quit
	case "/":
		return m.search.Focus()
	case "tab":
		if !m.resourcePacks {
			m.filter = (m.filter + 1) % 4
			m.cursor = 0
		}
	case "up", "k":
		m.cursor = max(0, m.cursor-1)
	case "down", "j":
		m.cursor = min(m.cursor+1, max(0, len(visible)-1))
	case "pgup":
		m.cursor = max(0, m.cursor-m.visibleHeight())
	case "pgdown":
		m.cursor = min(m.cursor+m.visibleHeight(), max(0, len(visible)-1))
	case "enter":
		if m.hasChanges() {
			m.review, m.reviewCursor = true, 0
		}
	case "space", " ", "u", "d":
		if len(visible) > 0 {
			m.changeItem(visible[m.cursor], key)
		}
	}
	return nil
}

func (m *contentEditor) changeItem(index int, key string) {
	item := m.items[index]
	if key == "space" || key == " " {
		item.enabled = !item.enabled
		if m.resourcePacks {
			m.items = slices.Delete(m.items, index, index+1)
			if item.enabled {
				m.items = slices.Insert(m.items, 0, item)
			} else {
				m.items = append(m.items, item)
			}
		} else {
			m.items[index] = item
		}
	} else if m.resourcePacks && item.enabled {
		other := index + 1
		if key == "u" {
			other = index - 1
		}
		if other >= 0 && other < len(m.items) && m.items[other].enabled {
			m.items[index], m.items[other] = m.items[other], m.items[index]
		}
	}
	visible := m.visibleItems()
	if next := slices.IndexFunc(visible, func(i int) bool { return m.items[i].file == item.file }); next >= 0 {
		m.cursor = next
	} else {
		m.cursor = min(m.cursor, max(0, len(visible)-1))
	}
}

func (m *contentEditor) visibleItems() []int {
	var visible []int
	needle := strings.ToLower(m.search.Value())
	for i, item := range m.items {
		if (m.filter == 1 && !item.enabled) || (m.filter == 2 && item.enabled) || (m.filter == 3 && !item.problem) {
			continue
		}
		haystack := strings.ToLower(item.file + " " + item.label + " " + strings.Join(item.mods, " "))
		if strings.Contains(haystack, needle) {
			visible = append(visible, i)
		}
	}
	return visible
}

func (m *contentEditor) resourceOrder() []string {
	var order []string
	if m.resourcePacks {
		for _, item := range m.items {
			if item.enabled {
				order = append(order, item.file)
			}
		}
	}
	return order
}

func (m *contentEditor) modEdits() []engine.ModEdit {
	var edits []engine.ModEdit
	for _, item := range m.items {
		if item.initial != item.enabled {
			edits = append(edits, engine.ModEdit{File: item.file, Enabled: item.enabled})
		}
	}
	return edits
}

func (m *contentEditor) hasChanges() bool {
	if m.resourcePacks {
		return !slices.Equal(m.initialOrder, m.resourceOrder())
	}
	return len(m.modEdits()) > 0
}

func (m *contentEditor) visibleHeight() int { return max(1, m.height-7) }

func (m *contentEditor) View() tea.View {
	lines := []string{terminalCell(m.scope), ""}
	if m.review {
		preview := m.previewLines()
		start := min(m.reviewCursor, max(0, len(preview)-m.visibleHeight()))
		lines = append(lines, preview[start:min(len(preview), start+m.visibleHeight())]...)
		lines = append(lines, "", "Enter Save   Esc Back   ↑/↓ Scroll")
	} else {
		lines = append(lines, m.editorLines()...)
	}
	for i, line := range lines {
		lines[i] = lipgloss.NewStyle().MaxWidth(m.width).Render(line)
	}
	view := tea.NewView(strings.Join(lines, "\n"))
	view.AltScreen = true
	return view
}

func (m *contentEditor) editorLines() []string {
	var lines []string
	if !m.resourcePacks {
		lines = append(lines, "Mods  /  "+[]string{"All", "Enabled", "Disabled", "Problems"}[m.filter])
	} else {
		lines = append(lines, "Resource packs  /  highest priority first")
	}
	if m.search.Focused() || m.search.Value() != "" {
		lines = append(lines, m.search.View())
	} else {
		lines = append(lines, "")
	}
	visible := m.visibleItems()
	start := min(max(0, m.cursor-m.visibleHeight()+1), max(0, len(visible)-m.visibleHeight()))
	for i := start; i < min(len(visible), start+m.visibleHeight()); i++ {
		index := visible[i]
		item := m.items[index]
		marker, toggle := "  ", "[ ]"
		if i == m.cursor {
			marker = "> "
		}
		if item.enabled {
			toggle = "[x]"
			if m.resourcePacks {
				toggle = fmt.Sprintf("[%d]", index+1)
			}
		}
		label := terminalCell(item.label)
		if len(item.mods) > 1 {
			label += fmt.Sprintf("  (+%d in %s)", len(item.mods)-1, terminalCell(item.file))
		}
		if item.status != "" && item.status != "Unknown" && item.status != "Compatible" {
			label += "  " + terminalCell(item.status)
		}
		lines = append(lines, marker+toggle+" "+label)
	}
	if len(visible) == 0 {
		lines = append(lines, "No matching entries.")
	}
	keys := "↑/↓ Browse   / Search   Space Toggle   Tab Filter"
	if m.resourcePacks {
		keys = "↑/↓ Browse   / Search   Space Toggle   u/d Move"
	}
	if m.search.Focused() {
		keys = "Enter Finish search   Esc Clear search"
	}
	lines = append(lines, "", keys)
	if !m.search.Focused() {
		lines = append(lines, "Enter Review   Esc Cancel")
	}
	return lines
}

func (m *contentEditor) previewLines() []string {
	var lines []string
	if m.resourcePacks {
		lines = append(lines, "Resource pack order")
		for i, name := range m.resourceOrder() {
			lines = append(lines, fmt.Sprintf("%d. %s", i+1, terminalCell(name)))
		}
		for _, item := range m.items {
			if item.initial && !item.enabled {
				lines = append(lines, "Disable "+terminalCell(item.file))
			}
		}
		return lines
	}
	for _, item := range m.items {
		if item.initial == item.enabled {
			continue
		}
		action := "Disable"
		if item.enabled {
			action = "Enable"
		}
		lines = append(lines, action+" "+terminalCell(item.file))
		for _, mod := range item.mods {
			lines = append(lines, "  "+terminalCell(mod))
		}
	}
	return lines
}
