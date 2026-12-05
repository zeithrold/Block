package cli

import (
	"context"
	"errors"
	"fmt"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"
)

type progressResult struct{ err error }

type progressMessage string

type progressModel struct {
	message  string
	spinner  spinner.Model
	complete tea.Cmd
	watch    tea.Cmd
	result   error
	finished bool
}

func (m progressModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.complete, m.watch)
}

func (m progressModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case progressResult:
		m.finished = true
		m.result = msg.err
		return m, tea.Quit
	case progressMessage:
		m.message = string(msg)
		return m, m.watch
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" || msg.String() == "esc" {
			m.finished = true
			m.result = context.Canceled
			return m, tea.Quit
		}
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m progressModel) View() tea.View {
	if m.finished || m.message == "" {
		return tea.NewView("")
	}
	return tea.NewView(m.spinner.View() + " " + m.message + "\n")
}

func withProgress(cmd *cobra.Command, message string, work func(context.Context) error) error {
	if !interactive(cmd) {
		if _, err := fmt.Fprintln(cmd.ErrOrStderr(), message); err != nil {
			return err
		}
		return work(cmd.Context())
	}
	ctx, cancel := context.WithCancel(cmd.Context())
	defer cancel()
	return runProgress(cmd, ctx, message, work, nil)
}

func runProgress(cmd *cobra.Command, ctx context.Context, message string, work func(context.Context) error, watch tea.Cmd) error {
	model := progressModel{
		message:  message,
		spinner:  spinner.New(spinner.WithSpinner(spinner.Dot)),
		complete: func() tea.Msg { return progressResult{err: work(ctx)} },
		watch:    watch,
	}
	result, err := tea.NewProgram(model, tea.WithContext(ctx), tea.WithInput(cmd.InOrStdin()), tea.WithOutput(cmd.ErrOrStderr())).Run()
	if err != nil {
		return errors.Join(ctx.Err(), err)
	}
	final, ok := result.(progressModel)
	if !ok {
		return errors.New("progress view returned an unexpected result")
	}
	return final.result
}
