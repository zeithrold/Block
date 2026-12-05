package main

import (
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/charmbracelet/x/term"
)

func terminalFile(w io.Writer) (*os.File, bool) {
	file, ok := w.(*os.File)
	return file, ok && term.IsTerminal(file.Fd())
}

func printTable(w io.Writer, headers []string, rows [][]string) error {
	t := table.New().
		Headers(headers...).
		BorderTop(false).BorderBottom(false).
		BorderLeft(false).BorderRight(false).
		BorderColumn(false).BorderHeader(false).
		StyleFunc(func(row, col int) lipgloss.Style {
			style := lipgloss.NewStyle()
			if col < len(headers)-1 {
				style = style.PaddingRight(2)
			}
			if row == table.HeaderRow {
				style = style.Bold(true)
			}
			return style
		})
	for _, row := range rows {
		cells := make([]string, len(row))
		for i, cell := range row {
			cells[i] = terminalCell(cell)
		}
		t.Row(cells...)
	}
	output := t.String()
	if file, ok := terminalFile(w); ok {
		if width, _, err := term.GetSize(file.Fd()); err == nil && width > 0 && width < lipgloss.Width(output) {
			output = t.Width(width).String()
		}
	}
	_, err := lipgloss.Fprintln(w, output)
	return err
}

func terminalCell(text string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '\t', '\n', '\r', '\u2028', '\u2029':
			return ' '
		default:
			if unicode.IsControl(r) {
				return -1
			}
			return r
		}
	}, text)
}

func printSuccess(w io.Writer, message string) error {
	if _, ok := terminalFile(w); !ok {
		_, err := fmt.Fprintln(w, message)
		return err
	}
	mark := lipgloss.NewStyle().Foreground(lipgloss.Color("2")).Render("✓")
	_, err := lipgloss.Fprintln(w, mark, message)
	return err
}
