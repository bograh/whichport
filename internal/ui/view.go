package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bograh/whichport/internal/scanner"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const detailLines = 5 // content lines inside the detail box

type column struct {
	title    string
	min      int
	flex     int // share of leftover width; 0 = fixed
	priority int // lower is dropped first when the terminal is narrow
	right    bool
	cell     func(e scanner.Entry) string
	style    func(base lipgloss.Style, e scanner.Entry) lipgloss.Style
}

func dash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func (m Model) columns() []column {
	plain := func(b lipgloss.Style, _ scanner.Entry) lipgloss.Style { return b }
	dimIfUnowned := func(b lipgloss.Style, e scanner.Entry) lipgloss.Style {
		if !e.Owned() {
			return b.Foreground(subtle)
		}
		return b
	}
	cols := []column{
		{title: "PORT", min: 6, priority: 9, right: true,
			cell: func(e scanner.Entry) string { return strconv.Itoa(e.LocalPort) },
			style: func(b lipgloss.Style, e scanner.Entry) lipgloss.Style {
				return b.Bold(true).Foreground(catColors[e.Category])
			}},
		{title: "PROTO", min: 6, priority: 6, cell: func(e scanner.Entry) string { return e.ProtoLabel() }, style: plain},
		{title: "ADDRESS", min: 15, flex: 1, priority: 4, cell: func(e scanner.Entry) string { return e.LocalAddr },
			style: func(b lipgloss.Style, e scanner.Entry) lipgloss.Style {
				if e.Exposure() == "localhost only" {
					return b.Foreground(dim)
				}
				return b
			}},
	}
	if m.showAll {
		cols = append(cols,
			column{title: "REMOTE", min: 21, flex: 1, priority: 3, cell: func(e scanner.Entry) string { return dash(e.Remote()) }, style: plain},
			column{title: "STATE", min: 11, priority: 5, cell: func(e scanner.Entry) string { return e.State },
				style: func(b lipgloss.Style, e scanner.Entry) lipgloss.Style {
					if e.Listening() {
						return b.Foreground(okColor)
					}
					return b.Foreground(dim)
				}},
		)
	}
	cols = append(cols,
		column{title: "PID", min: 7, priority: 7, right: true,
			cell: func(e scanner.Entry) string {
				if !e.Owned() {
					return "—"
				}
				return strconv.Itoa(e.PID)
			}, style: dimIfUnowned},
		column{title: "PROCESS", min: 12, flex: 2, priority: 8,
			cell: func(e scanner.Entry) string {
				if !e.Owned() {
					return "(hidden)"
				}
				return e.Process
			}, style: dimIfUnowned},
		column{title: "USER", min: 9, priority: 2, cell: func(e scanner.Entry) string { return e.User },
			style: func(b lipgloss.Style, e scanner.Entry) lipgloss.Style {
				if e.UID == 0 {
					return b.Foreground(warnColor)
				}
				return b
			}},
		column{title: "SERVICE", min: 14, flex: 3, priority: 7, cell: func(e scanner.Entry) string { return dash(e.Service) }, style: plain},
		column{title: "CATEGORY", min: 13, priority: 8,
			cell:  func(e scanner.Entry) string { return "● " + e.Category.String() },
			style: func(b lipgloss.Style, e scanner.Entry) lipgloss.Style { return b.Foreground(catColors[e.Category]) }},
	)
	return cols
}

const gap = 2

// layout fits columns to the terminal width, dropping low-priority ones if
// needed, and returns the columns with their final widths.
func (m Model) layout() ([]column, []int) {
	cols := m.columns()
	avail := m.width - 2 // cursor gutter
	for {
		total := 0
		for _, c := range cols {
			total += c.min
		}
		total += gap * (len(cols) - 1)
		if total <= avail || len(cols) <= 3 {
			widths := make([]int, len(cols))
			flexSum := 0
			for i, c := range cols {
				widths[i] = c.min
				flexSum += c.flex
			}
			extra := avail - total
			if extra > 0 && flexSum > 0 {
				given := 0
				last := -1
				for i, c := range cols {
					if c.flex == 0 {
						continue
					}
					add := extra * c.flex / flexSum
					widths[i] += add
					given += add
					last = i
				}
				widths[last] += extra - given
			}
			return cols, widths
		}
		// drop the lowest-priority column
		lo := 0
		for i, c := range cols {
			if c.priority < cols[lo].priority {
				lo = i
			}
		}
		cols = append(cols[:lo], cols[lo+1:]...)
	}
}

func fit(s string, w int, right bool) string {
	s = ansi.Truncate(s, w, "…")
	pad := w - ansi.StringWidth(s)
	if pad <= 0 {
		return s
	}
	if right {
		return strings.Repeat(" ", pad) + s
	}
	return s + strings.Repeat(" ", pad)
}

func (m Model) detailShown() bool { return m.showDetail && m.height >= 22 }

func (m Model) footer() string {
	if m.confirmKill {
		e, _ := m.selected()
		return confirmStyle.Render(fmt.Sprintf("Stop %s (pid %d) on port %d?", e.Process, e.PID, e.LocalPort)) +
			"  " + dimStyle.Render("y to confirm · any other key to cancel")
	}
	if m.updating {
		return " " + m.spin.View() + " " + updateStyle.Render("Updating whichport to "+m.newRelease.Tag+"…")
	}
	if m.updPrompt && !m.filtering {
		return updateStyle.Render(fmt.Sprintf("⬆ whichport %s is available (you have v%s). Update now?", m.newRelease.Tag, m.version)) +
			"  " + dimStyle.Render("y update · n later · s skip this version")
	}
	return lipgloss.NewStyle().PaddingLeft(1).Render(m.help.View(keys))
}

func (m Model) tableHeight() int {
	h := m.height - 4 /* title, tabs, filter/status, header */ - lipgloss.Height(m.footer())
	if m.detailShown() {
		h -= detailLines + 2
	}
	return max(1, h)
}

func (m Model) View() string {
	if m.width == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(m.titleBar())
	b.WriteByte('\n')
	b.WriteString(m.tabs())
	b.WriteByte('\n')
	b.WriteString(m.filterLine())
	b.WriteByte('\n')
	b.WriteString(m.table())
	if m.detailShown() {
		b.WriteByte('\n')
		b.WriteString(m.detail())
	}
	b.WriteByte('\n')
	b.WriteString(m.footer())
	return b.String()
}

func (m Model) titleBar() string {
	left := titleStyle.Render("⚓ whichport")

	listening, procs := 0, map[int]bool{}
	hidden := 0
	for _, e := range m.all {
		if e.Listening() {
			listening++
		}
		if e.Owned() {
			procs[e.PID] = true
		} else {
			hidden++
		}
	}
	stats := " " + statNum.Render(strconv.Itoa(listening)) + statStyle.Render(" listening") +
		statStyle.Render(" · ") + statNum.Render(strconv.Itoa(len(procs))) + statStyle.Render(" processes")
	if m.showAll {
		stats += statStyle.Render(" · ") + statNum.Render(strconv.Itoa(len(m.all))) + statStyle.Render(" sockets")
	}
	if hidden > 0 {
		stats += statStyle.Render(" · ") + warnStyle.Render(fmt.Sprintf("%d hidden — "+scanner.ElevateHint+" for full details", hidden))
	}

	var right string
	switch {
	case m.scanning:
		right = m.spin.View() + dimStyle.Render(" scanning")
	case m.paused:
		right = warnStyle.Render("⏸ paused")
	case !m.lastScan.IsZero():
		right = dimStyle.Render("↻ " + m.lastScan.Format("15:04:05"))
	}
	if m.newRelease != nil && !m.updPrompt && !m.updating {
		right = updateStyle.Render("⬆ "+m.newRelease.Tag+" available") + " " + right
	}
	space := m.width - lipgloss.Width(left) - lipgloss.Width(stats) - lipgloss.Width(right) - 1
	if space < 1 {
		return ansi.Truncate(left+stats, m.width, "…")
	}
	return left + stats + strings.Repeat(" ", space) + right
}

func (m Model) tabs() string {
	counts := map[scanner.Category]int{}
	matched := m.textMatched()
	for _, e := range matched {
		counts[e.Category]++
	}
	var parts []string
	render := func(label string, n int, active bool, c lipgloss.TerminalColor) string {
		s := fmt.Sprintf("%s %d", label, n)
		if active {
			return activeTabStyle.Foreground(lipgloss.Color("#FFFFFF")).Background(c).Render(s)
		}
		return tabStyle.Render(s)
	}
	parts = append(parts, render("All", len(matched), m.cat == -1, accent))
	for i, c := range scanner.Categories() {
		if counts[c] == 0 && m.cat != i {
			continue
		}
		parts = append(parts, render(c.String(), counts[c], m.cat == i, catColors[c]))
	}
	return ansi.Truncate(strings.Join(parts, ""), m.width, "…")
}

func (m Model) filterLine() string {
	if m.filtering {
		return m.filter.View()
	}
	var left string
	if v := m.filter.Value(); v != "" {
		left = cursorBar.Render("/ ") + v + dimStyle.Render("  (esc to clear)")
	}
	var right string
	switch {
	case m.err != nil:
		right = errStyle.Render("✗ " + m.err.Error())
	case m.status != "":
		if m.statusErr {
			right = errStyle.Render("✗ " + m.status)
		} else {
			right = okStyle.Render("✓ " + m.status)
		}
	default:
		right = dimStyle.Render("sort: " + m.sortKey.String())
	}
	space := m.width - lipgloss.Width(left) - lipgloss.Width(right) - 1
	if space < 1 {
		return ansi.Truncate(left+"  "+right, m.width, "…")
	}
	return left + strings.Repeat(" ", space) + right
}

func (m Model) table() string {
	cols, widths := m.layout()
	h := m.tableHeight()
	var lines []string

	hdr := make([]string, len(cols))
	for i, c := range cols {
		t := c.title
		if (c.title == "PORT" && m.sortKey == scanner.SortPort) ||
			(c.title == "PROCESS" && m.sortKey == scanner.SortProcess) ||
			(c.title == "CATEGORY" && m.sortKey == scanner.SortCategory) ||
			(c.title == "PID" && m.sortKey == scanner.SortPID) {
			t += "▾"
		}
		hdr[i] = fit(t, widths[i], c.right)
	}
	lines = append(lines, headerStyle.Render("  "+strings.Join(hdr, strings.Repeat(" ", gap))))

	if len(m.rows) == 0 {
		msg := "No listening ports found."
		switch {
		case !m.loaded:
			msg = "Scanning…"
		case m.filter.Value() != "" || m.cat != -1:
			msg = "Nothing matches the current filter. Press esc to clear it."
		}
		lines = append(lines, "", lipgloss.PlaceHorizontal(m.width, lipgloss.Center, dimStyle.Render(msg)))
	}

	end := min(len(m.rows), m.offset+h)
	for i := m.offset; i < end; i++ {
		e := m.rows[i]
		sel := i == m.cursor
		base := rowStyle
		gutter := "  "
		if sel {
			base = selRowStyle
			gutter = cursorBar.Background(selBg).Render("▌ ")
		}
		cells := make([]string, len(cols))
		for j, c := range cols {
			cells[j] = c.style(base, e).Render(fit(c.cell(e), widths[j], c.right))
		}
		sep := base.Render(strings.Repeat(" ", gap))
		line := gutter + strings.Join(cells, sep)
		if pad := m.width - lipgloss.Width(line); pad > 0 {
			line += base.Render(strings.Repeat(" ", pad))
		}
		lines = append(lines, line)
	}
	for len(lines) < h+1 {
		lines = append(lines, "")
	}
	// scroll indicator on the header line
	if len(m.rows) > h {
		ind := dimStyle.Render(fmt.Sprintf(" %d–%d of %d ", m.offset+1, end, len(m.rows)))
		if w := lipgloss.Width(lines[0]); w+lipgloss.Width(ind) < m.width {
			lines[0] += strings.Repeat(" ", m.width-w-lipgloss.Width(ind)) + ind
		}
	}
	return strings.Join(lines, "\n")
}

func (m Model) detail() string {
	inner := m.width - 4
	e, ok := m.selected()
	var rows []string
	row := func(label, val string) string {
		return labelStyle.Render(label) + ansi.Truncate(val, inner-12, "…")
	}
	if !ok {
		rows = []string{dimStyle.Render("Select a row to see details.")}
	} else {
		head := lipgloss.NewStyle().Bold(true).Foreground(catColors[e.Category]).
			Render(fmt.Sprintf("Port %d/%s", e.LocalPort, e.ProtoLabel()))
		if e.Service != "" {
			head += "  " + lipgloss.NewStyle().Bold(true).Render(e.Service)
		}
		head += "  " + catBadge(e.Category)
		if e.InContainer {
			head += dimStyle.Render("  (in container)")
		}
		rows = append(rows, head)

		if e.Owned() {
			rows = append(rows, row("Process", fmt.Sprintf("%s  %s  %s",
				lipgloss.NewStyle().Bold(true).Render(e.Process),
				dimStyle.Render("pid "+strconv.Itoa(e.PID)),
				dimStyle.Render("user "+dash(e.User)))))
			cmd := e.Cmdline
			if cmd == "" {
				cmd = e.Exe
			}
			rows = append(rows, row("Command", dash(cmd)))
		} else {
			rows = append(rows, row("Process", warnStyle.Render("not visible to this user")+dimStyle.Render("  owner uid "+strconv.Itoa(e.UID)+" ("+e.User+")")))
			rows = append(rows, row("Command", dimStyle.Render(scanner.ElevateHint+" to see which process holds this port")))
		}

		if e.Listening() {
			exp := e.Exposure()
			style := okStyle
			if exp == "all interfaces" {
				style = warnStyle
			}
			conns := "no active connections"
			if e.Connections == 1 {
				conns = "1 active connection"
			} else if e.Connections > 1 {
				conns = strconv.Itoa(e.Connections) + " active connections"
			}
			rows = append(rows, row("Listening", style.Render(exp)+dimStyle.Render(" ("+e.Local()+") · "+conns)))
		} else {
			rows = append(rows, row("Connection", e.Local()+" → "+e.Remote()+dimStyle.Render("  "+e.State)))
		}
		rows = append(rows, row("Why", dimStyle.Render(dash(e.Reason))))
	}
	for len(rows) < detailLines {
		rows = append(rows, "")
	}
	return detailBox.Width(m.width - 2).Render(strings.Join(rows[:detailLines], "\n"))
}
