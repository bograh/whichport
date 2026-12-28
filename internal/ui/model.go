// Package ui is the interactive bubbletea front-end for whichport.
package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/bograh/whichport/internal/scanner"
	"github.com/bograh/whichport/internal/update"
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

const refreshEvery = 2 * time.Second

// Config holds startup options from the command line.
type Config struct {
	All          bool   // show every socket, not just listeners
	Filter       string // initial filter text
	Version      string // version of this binary
	CheckUpdates bool   // look for a newer release on start
}

type (
	scanMsg struct {
		res scanner.Result
		err error
		at  time.Time
	}
	tickMsg   time.Time
	killedMsg struct {
		e   scanner.Entry
		err error
	}
	clearStatusMsg struct{ id int }

	updateAvailableMsg struct{ rel update.Release }
	updateDoneMsg      struct {
		rel update.Release
		err error
	}
)

// Model is the root bubbletea model.
type Model struct {
	all     []scanner.Entry // last scan, already filtered by showAll
	rows    []scanner.Entry // after text + category filter, sorted
	partial bool
	err     error

	cursor, offset int
	width, height  int

	cat        int // -1 = all, otherwise index into scanner.Categories()
	sortKey    scanner.SortKey
	showAll    bool
	showDetail bool
	paused     bool
	scanning   bool
	lastScan   time.Time
	loaded     bool

	filter    textinput.Model
	filtering bool

	confirmKill bool

	status    string
	statusErr bool
	statusID  int

	spin spinner.Model
	help help.Model

	version      string
	checkUpdates bool
	newRelease   *update.Release // set when a newer release exists
	updPrompt    bool            // asking the user whether to update
	updating     bool
	restart      bool // quit so main can start the updated binary
}

// UpdatedTo reports whether the user installed an update from the TUI, and
// which version, so the caller can restart into it.
func (m Model) UpdatedTo() (string, bool) {
	if m.restart && m.newRelease != nil {
		return m.newRelease.Version(), true
	}
	return "", false
}

// New builds the initial model.
func New(cfg Config) Model {
	ti := textinput.New()
	ti.Prompt = "/ "
	ti.Placeholder = "port, process, service, user…"
	ti.CharLimit = 64
	ti.PromptStyle = cursorBar
	ti.SetValue(cfg.Filter)

	sp := spinner.New()
	sp.Spinner = spinner.MiniDot
	sp.Style = dimStyle

	h := help.New()
	h.Styles.ShortKey = dimStyle.Bold(true)
	h.Styles.ShortDesc = subtleStyle
	h.Styles.FullKey = dimStyle.Bold(true)
	h.Styles.FullDesc = subtleStyle
	h.Styles.ShortSeparator = subtleStyle
	h.Styles.FullSeparator = subtleStyle

	return Model{
		cat:        -1,
		showAll:    cfg.All,
		showDetail: true,
		filter:     ti,
		spin:       sp,
		help:       h,
		scanning:   true,

		version:      cfg.Version,
		checkUpdates: cfg.CheckUpdates,
	}
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{scanCmd(m.showAll), m.spin.Tick, tickCmd()}
	if m.checkUpdates {
		cmds = append(cmds, checkUpdateCmd(m.version))
	}
	return tea.Batch(cmds...)
}

// checkUpdateCmd looks for a newer release in the background. Failures are
// silent: a missing network should never get in the way of the tool.
func checkUpdateCmd(current string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		rel, ok, err := update.Check(ctx, current)
		if err != nil || !ok {
			return nil
		}
		return updateAvailableMsg{rel}
	}
}

func applyUpdateCmd(rel update.Release) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		_, err := update.Apply(ctx, rel, nil)
		return updateDoneMsg{rel: rel, err: err}
	}
}

func scanCmd(all bool) tea.Cmd {
	return func() tea.Msg {
		res, err := scanner.Scan(scanner.Options{All: all})
		return scanMsg{res: res, err: err, at: time.Now()}
	}
}

func tickCmd() tea.Cmd {
	return tea.Tick(refreshEvery, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func killCmd(e scanner.Entry) tea.Cmd {
	return func() tea.Msg {
		return killedMsg{e: e, err: scanner.Terminate(e.PID)}
	}
}

func (m *Model) setStatus(s string, isErr bool) tea.Cmd {
	m.status, m.statusErr = s, isErr
	m.statusID++
	id := m.statusID
	return tea.Tick(4*time.Second, func(time.Time) tea.Msg { return clearStatusMsg{id} })
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.Width = msg.Width
		m.filter.Width = max(10, msg.Width-6)
		m.clamp()
		return m, nil

	case scanMsg:
		m.scanning = false
		m.lastScan = msg.at
		if msg.err != nil {
			m.err = msg.err
			return m, nil
		}
		m.err = nil
		m.loaded = true
		sel, hadSel := m.selected()
		m.all, m.partial = msg.res.Entries, msg.res.Partial
		m.rebuild()
		if hadSel {
			m.reselect(sel)
		}
		return m, nil

	case tickMsg:
		cmds := []tea.Cmd{tickCmd()}
		if !m.paused && !m.scanning && !m.confirmKill {
			m.scanning = true
			cmds = append(cmds, scanCmd(m.showAll))
		}
		return m, tea.Batch(cmds...)

	case killedMsg:
		var cmd tea.Cmd
		if msg.err != nil {
			text := msg.err.Error()
			if errors.Is(msg.err, syscall.EPERM) {
				text = "permission denied (" + scanner.ElevateHint + ")"
			}
			cmd = m.setStatus(fmt.Sprintf("could not stop %s (pid %d): %s", msg.e.Process, msg.e.PID, text), true)
		} else {
			cmd = m.setStatus(fmt.Sprintf("stopped %s (pid %d), freeing port %d", msg.e.Process, msg.e.PID, msg.e.LocalPort), false)
		}
		m.scanning = true
		return m, tea.Batch(cmd, tea.Tick(400*time.Millisecond, func(time.Time) tea.Msg {
			return scanCmd(m.showAll)()
		}))

	case updateAvailableMsg:
		rel := msg.rel
		m.newRelease = &rel
		m.updPrompt = true
		return m, nil

	case updateDoneMsg:
		m.updating = false
		m.updPrompt = false
		if msg.err != nil {
			return m, m.setStatus("update failed: "+msg.err.Error(), true)
		}
		m.restart = true
		return m, tea.Quit

	case clearStatusMsg:
		if msg.id == m.statusID {
			m.status = ""
		}
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}

	if m.confirmKill {
		m.confirmKill = false
		if msg.String() == "y" || msg.String() == "Y" {
			if e, ok := m.selected(); ok {
				return m, killCmd(e)
			}
		}
		return m, m.setStatus("kill cancelled", false)
	}

	if m.updating {
		if key.Matches(msg, keys.Quit) {
			return m, m.setStatus("update in progress, please wait", false)
		}
	} else if m.updPrompt && !m.filtering {
		switch msg.String() {
		case "y", "Y", "u":
			m.updating = true
			return m, applyUpdateCmd(*m.newRelease)
		case "n", "N", "esc":
			m.updPrompt = false
			return m, m.setStatus("update postponed; run whichport --update any time", false)
		case "s", "S":
			m.updPrompt = false
			update.Skip(*m.newRelease)
			return m, m.setStatus("skipped "+m.newRelease.Tag+"; you'll be asked again for the next release", false)
		}
	}

	if m.filtering {
		switch msg.String() {
		case "esc":
			m.filtering = false
			m.filter.Blur()
			m.filter.SetValue("")
			m.rebuild()
			return m, nil
		case "enter", "down", "up":
			m.filtering = false
			m.filter.Blur()
			return m, nil
		}
		var cmd tea.Cmd
		m.filter, cmd = m.filter.Update(msg)
		m.cursor, m.offset = 0, 0
		m.rebuild()
		return m, cmd
	}

	switch {
	case key.Matches(msg, keys.Quit):
		return m, tea.Quit
	case key.Matches(msg, keys.Up):
		m.cursor--
	case key.Matches(msg, keys.Down):
		m.cursor++
	case key.Matches(msg, keys.PageUp):
		m.cursor -= m.tableHeight()
	case key.Matches(msg, keys.PageDown):
		m.cursor += m.tableHeight()
	case key.Matches(msg, keys.Top):
		m.cursor = 0
	case key.Matches(msg, keys.Bottom):
		m.cursor = len(m.rows) - 1
	case key.Matches(msg, keys.Filter):
		m.filtering = true
		return m, m.filter.Focus()
	case key.Matches(msg, keys.ClearFilter):
		if m.filter.Value() != "" || m.cat != -1 {
			m.filter.SetValue("")
			m.cat = -1
			m.rebuild()
		}
	case key.Matches(msg, keys.NextCat), key.Matches(msg, keys.PrevCat):
		d := 1
		if key.Matches(msg, keys.PrevCat) {
			d = -1
		}
		// Cycle only through tabs that currently have entries.
		tabs := []int{-1}
		present := map[scanner.Category]bool{}
		for _, e := range m.textMatched() {
			present[e.Category] = true
		}
		for i, c := range scanner.Categories() {
			if present[c] {
				tabs = append(tabs, i)
			}
		}
		pos := 0
		for i, t := range tabs {
			if t == m.cat {
				pos = i
			}
		}
		m.cat = tabs[(pos+d+len(tabs))%len(tabs)]
		m.cursor, m.offset = 0, 0
		m.rebuild()
	case key.Matches(msg, keys.Sort):
		m.sortKey = m.sortKey.Next()
		sel, ok := m.selected()
		m.rebuild()
		if ok {
			m.reselect(sel)
		}
		return m, m.setStatus("sorted by "+m.sortKey.String(), false)
	case key.Matches(msg, keys.All):
		m.showAll = !m.showAll
		m.scanning = true
		label := "listening ports only"
		if m.showAll {
			label = "all sockets (incl. established connections)"
		}
		return m, tea.Batch(scanCmd(m.showAll), m.setStatus("showing "+label, false))
	case key.Matches(msg, keys.Detail):
		m.showDetail = !m.showDetail
	case key.Matches(msg, keys.Refresh):
		m.scanning = true
		return m, scanCmd(m.showAll)
	case key.Matches(msg, keys.Pause):
		m.paused = !m.paused
		if m.paused {
			return m, m.setStatus("auto-refresh paused", false)
		}
		return m, m.setStatus("auto-refresh resumed", false)
	case key.Matches(msg, keys.Kill):
		e, ok := m.selected()
		switch {
		case !ok:
		case !e.Owned():
			return m, m.setStatus("owning process unknown; "+scanner.ElevateHint+" to manage it", true)
		case e.PID == os.Getpid():
			return m, m.setStatus("that's whichport itself", true)
		default:
			m.confirmKill = true
		}
	case key.Matches(msg, keys.Help):
		m.help.ShowAll = !m.help.ShowAll
	}
	m.clamp()
	return m, nil
}

// rebuild recomputes the visible rows from the last scan.
func (m *Model) rebuild() {
	q := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	cats := scanner.Categories()
	m.rows = m.rows[:0]
	for _, e := range m.all {
		if m.cat >= 0 && e.Category != cats[m.cat] {
			continue
		}
		if q != "" && !matches(e, q) {
			continue
		}
		m.rows = append(m.rows, e)
	}
	scanner.SortBy(m.rows, m.sortKey)
	m.clamp()
}

// textMatched returns entries matching the text filter, ignoring the
// category tab, so tabs can show counts.
func (m Model) textMatched() []scanner.Entry {
	q := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	if q == "" {
		return m.all
	}
	var out []scanner.Entry
	for _, e := range m.all {
		if matches(e, q) {
			out = append(out, e)
		}
	}
	return out
}

func matches(e scanner.Entry, q string) bool {
	// ":8080" or a bare number match the port exactly.
	if p, err := strconv.Atoi(strings.TrimPrefix(q, ":")); err == nil {
		return e.LocalPort == p || e.PID == p || (e.RemotePort == p && !e.Listening())
	}
	hay := strings.ToLower(strings.Join([]string{
		e.Proto, e.Local(), e.Remote(), e.State, e.Process, e.Cmdline,
		e.User, e.Service, e.Category.String(),
	}, " "))
	for _, w := range strings.Fields(q) {
		if !strings.Contains(hay, w) {
			return false
		}
	}
	return true
}

func rowKey(e scanner.Entry) string {
	return e.Proto + e.Local() + e.Remote() + strconv.Itoa(e.PID)
}

func (m Model) selected() (scanner.Entry, bool) {
	if m.cursor < 0 || m.cursor >= len(m.rows) {
		return scanner.Entry{}, false
	}
	return m.rows[m.cursor], true
}

func (m *Model) reselect(e scanner.Entry) {
	k := rowKey(e)
	for i, r := range m.rows {
		if rowKey(r) == k {
			m.cursor = i
			break
		}
	}
	m.clamp()
}

func (m *Model) clamp() {
	if m.cursor >= len(m.rows) {
		m.cursor = len(m.rows) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	h := m.tableHeight()
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+h {
		m.offset = m.cursor - h + 1
	}
	if maxOff := max(0, len(m.rows)-h); m.offset > maxOff {
		m.offset = maxOff
	}
	if m.offset < 0 {
		m.offset = 0
	}
}
