package tui

import (
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"go.dalton.dog/bubbleup"
)

func Update(
	msg tea.Msg,
	m Model,
) (Model, tea.Cmd) {
	var alertCmd tea.Cmd

	if shouldUpdateAlert(msg) {
		alertModel, cmd :=
			m.AlertModel.Update(msg)

		// The nested models return themselves through the
		// tea.Model interface; a failed match keeps the
		// current state instead of panicking.
		if alert, ok := alertModel.(bubbleup.AlertModel); ok {
			m.AlertModel = alert
		}

		alertCmd = cmd
	}

	next, appCmd := updateApp(
		msg,
		m,
	)

	if next.State != m.State &&
		next.HoveredAction != "" {
		next.HoveredAction = ""

		appCmd =
			tea.Batch(
				appCmd,
				setMousePointer(""),
			)
	}

	return next, tea.Batch(
		alertCmd,
		appCmd,
	)
}

// Update routes Bubble Tea messages to the appropriate handler.
func updateApp(
	msg tea.Msg,
	m Model,
) (Model, tea.Cmd) {
	// The update offer box is the topmost surface of the
	// application: while it shows it consumes every message until
	// the choice is made or the installation completes.
	if m.UpdatePromptVisible {
		return handleUpdatePrompt(msg, m)
	}

	// Interactive search results must still be consumed
	// after leaving the search screen so an old in-flight
	// request cannot leave SearchInFlight stuck forever.
	if result, ok := msg.(interactiveSearchResultMsg); ok {
		return handleInteractiveSearchResult(
			result,
			m,
		)
	}

	switch msg := msg.(type) {
	case updateCheckResultMsg:
		return handleUpdateCheckResult(
			msg,
			m,
		)

	case setupLogPipeMsg:
		return handleSetupLogPipe(
			msg,
			m,
		)

	case logMsg:
		return handleLogMsg(
			msg,
			m,
		)

	case spinner.TickMsg:
		if !m.IsDownloading {
			return m, nil
		}

		var cmd tea.Cmd
		m.DownloadSpinner, cmd = m.DownloadSpinner.Update(msg)
		return m, cmd
	}

	if mouseMsg, ok :=
		msg.(tea.MouseMsg); ok {

		if next, cmd, handled :=
			handleMouseUpdate(
				mouseMsg,
				m,
			); handled {
			return next, cmd
		}
	}

	if isMainViewState(m.State) {
		if m.LogsVisible {
			switch msg.(type) {
			case tea.KeyMsg,
				tea.WindowSizeMsg,
				tea.MouseMsg:
				return handleLogOverlayUpdate(
					msg,
					m,
				)
			}
		}

		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			if shouldToggleLogs(keyMsg) {
				return openLogOverlay(m), nil
			}
		}
	}

	if m.State == StateDestinationPicker {
		return handleDestinationPickerUpdate(
			msg,
			m,
		)
	}

	if m.State == StateProviderSelection {
		return handleProviderSelectionUpdate(
			msg,
			m,
		)
	}

	if m.State == StateInteractiveSearch {
		return handleInteractiveSearchUpdate(
			msg,
			m,
		)
	}

	if m.State == StateScanSelection {
		return handleSelectionUpdate(
			msg,
			m,
		)
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height

		m = resizeLogViewport(m)

		return m, nil

	case scanPathResultMsg:
		return handleScanPathResult(
			msg,
			m,
		)

	case entriesResultMsg:
		return handleEntriesResult(
			msg,
			m,
		)

	case volumesResultMsg:
		return handleVolumesResult(
			msg,
			m,
		)

	case tea.KeyMsg:
		if m.State == StateRangeSelection {
			return handleRangeUpdate(
				msg,
				m,
			)
		}

		if m.State == StateOptionalSettings {
			return handleOptionalSettingsUpdate(
				msg,
				m,
			)
		}

		return handleFormUpdate(
			msg,
			m,
		)
	}

	return updateSearchReady(m), nil
}

// shouldUpdateAlert keeps high-frequency messages away from the
// toast model: while a toast is active, bubbleup re-arms a 100ms
// tick for every message it sees, so mouse motion, download log
// lines and spinner ticks would each spawn a self-sustaining tick
// chain and flood the event loop. Toasts never react to these
// streams; their lifecycle rides their own alerts and ticks.
func shouldUpdateAlert(msg tea.Msg) bool {
	switch msg.(type) {
	case tea.MouseMsg,
		logMsg,
		spinner.TickMsg:
		return false
	}

	return true
}
