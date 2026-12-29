package main

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func tm(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "tmux", args...).Output()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if err != nil {
		return "", fmt.Errorf("tmux %s failed: %w", args[0], err)
	}
	return strings.TrimSuffix(string(out), "\n"), nil
}

//go:embed VERSION
var version string

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "doctor" || os.Args[1] == "--doctor") {
		os.Exit(runDoctor(os.Args[2:], os.Stdout))
	}
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: orbit [options] | orbit doctor [--offline]")
		flag.PrintDefaults()
	}
	background := flag.Bool("background", false, "refresh GitHub and cleanup caches while @orbit-background is on")
	showVersion := flag.Bool("version", false, "print the Orbit version")
	style := flag.String("orby", "", "use Orbit Symbols (visor, scout, mini)")
	proof := flag.Bool("symbol-preview", false, "preview all Orbit Symbols outside tmux")
	useSymbols := flag.Bool("symbols", os.Getenv("ORBIT_SYMBOLS") == "1", "use the optional Orbit Symbols font")
	back := flag.Bool("back", false, "return to the previous Orbit pane")
	next := flag.Bool("next", false, "jump to the next waiting pane")
	from := flag.String("from", "", "originating pane for --next")
	tree := flag.Bool("workspace", false, "open the workspace tree")
	overviewFlag := flag.Bool("overview", false, "open the activity overview")
	persistent := flag.Bool("dashboard", false, "keep Orbit open in this terminal after a jump")
	agentsFlag := flag.Bool("agents", false, "open tracked agents")
	prsFlag := flag.Bool("prs", false, "open pull requests")
	cleanupFlag := flag.Bool("cleanup", false, "open combined cleanup")
	inbox := flag.Bool("inbox", false, "open the attention inbox")
	client := flag.String("client", "", "initiating client name for tmux bindings")
	ui := flag.Bool("ui", false, "render inside an existing popup")
	flag.Parse()
	if *showVersion {
		fmt.Println("tmux-orbit", strings.TrimSpace(version))
		return
	}
	if *background {
		if err := runBackground(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	explicitSymbols := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "symbols" {
			explicitSymbols = true
		}
	})
	if *style == "" && !explicitSymbols {
		name, configured := os.LookupEnv("ORBIT_SYMBOLS")
		if !configured && !*proof && !*next && !*back && (*persistent || os.Getenv("TMUX") == "") {
			preset, _ := tm("show-environment", "-g", "ORBIT_SYMBOLS")
			name, _ = strings.CutPrefix(preset, "ORBIT_SYMBOLS=")
		}
		switch name {
		case "1":
			*useSymbols = true
		case "visor", "scout", "mini":
			*style = name
		}
	}
	variant := 0
	if *style != "" {
		for i, name := range orbyNames {
			if *style == name {
				variant = i + 1
			}
		}
		if variant == 0 {
			fmt.Fprintln(os.Stderr, "--orby expects visor, scout or mini")
			os.Exit(2)
		}
	}
	if *proof {
		if _, err := tea.NewProgram(symbolPreview{variant: max(1, variant)}).Run(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	view := ""
	for _, f := range []struct {
		set  bool
		name string
	}{{*tree, "workspace"}, {*overviewFlag, "overview"}, {*inbox, "inbox"}, {*agentsFlag, "agents"}, {*prsFlag, "prs"}, {*cleanupFlag, "cleanup"}} {
		if f.set {
			if view != "" {
				fmt.Fprintln(os.Stderr, "orbit: choose one opening view")
				os.Exit(2)
			}
			view = f.name
		}
	}
	if err := run(view, *client, *persistent, *ui, *next, *back, *from, *useSymbols, explicitSymbols, variant); err != nil {
		fmt.Fprintln(os.Stderr, "orbit:", err)
		os.Exit(1)
	}
}

func run(view, client string, persistent, ui, next, back bool, from string, useSymbols, explicitSymbols bool, variant int) error {
	if (next || back) && (next && back || view != "" || persistent || ui) {
		return errors.New("--next and --back run alone without a picker")
	}
	if persistent && ui {
		return errors.New("--dashboard cannot run in a popup")
	}
	if !next && !back && !ui && os.Getenv("TMUX") == "" {
		persistent = true
	}
	if persistent {
		ui = true
		if client == "" && os.Getenv("TMUX") == "" {
			names, err := tm("list-clients", "-F", "#{client_name}")
			if err != nil || names == "" {
				return errors.New("attach a tmux client in another terminal first")
			}
			if strings.Contains(names, "\n") {
				return fmt.Errorf("multiple attached clients, select one with --client (%s)", strings.ReplaceAll(names, "\n", ", "))
			}
			client = names
		}
	}
	if client == "" {
		var err error
		client, err = tm("display-message", "-p", "#{client_name}")
		if err != nil || client == "" {
			return errors.New("launch from an attached tmux client")
		}
	}
	var state orbitClient
	if next || back || ui {
		var err error
		state, err = clientFor(client)
		if err != nil {
			return err
		}
	}
	if back {
		return state.jumpBack()
	}
	if next {
		if from == "" {
			_, from, _ = strings.Cut(state.origin, ".")
		}
		snap := load()
		if snap.err != nil {
			return snap.err
		}
		if snap.standalone {
			_, err := tm("display-message", "-c", client, "Orbit · Install tmux-attention for request navigation")
			return err
		}
		target := nextRequest(snap.panes, from)
		if target == "" {
			_, err := tm("display-message", "-c", client, "Orbit · No other requests waiting")
			return err
		}
		return state.jump(target)
	}
	if !ui {
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		args := []string{"display-popup", "-c", client, "-E", "-B", "-w", "90%", "-h", "88%"}
		if os.Getenv("ORBIT_AUTO_LINK") == "0" {
			args = append(args, "-e", "ORBIT_AUTO_LINK=0")
		}
		args = append(args, exe, "--ui", "--client", client)
		// Let the popup inherit the server preset when launched from an older shell.
		if explicitSymbols || useSymbols || os.Getenv("ORBIT_SYMBOLS") != "" {
			args = append(args, "--symbols="+strconv.FormatBool(useSymbols))
		}
		if variant > 0 {
			args = append(args, "--orby", orbyNames[variant-1])
		}
		if view != "" {
			args = append(args, "--"+view)
		}
		cmd := exec.Command("tmux", args...)
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}
	if err := ensureOrbitCommand(); err != nil {
		fmt.Fprintln(os.Stderr, "orbit: could not create ~/.local/bin/orbit:", err)
	}
	m := newModel(view == "inbox")
	m.pr.pullConfig = configurePulls(state.origin)
	m.previous = state.read("back")
	m.visit = state.read("visit")
	m.orbitSymbols = (useSymbols || variant > 0) && !m.plain
	m.orby = variant
	if m.orbitSymbols {
		settings, err := tm("display-message", "-p", "-c", client, "#{E:@orbit_tab_left}#{E:@orbit_tab_right}|#{@orbit-activity-graph}|#{@orbit-frame}")
		caps, graph, _ := strings.Cut(settings, "|")
		graph, frame, _ := strings.Cut(graph, "|")
		m.squareFrameEnabled = err == nil && frame == "square-medium"
		m.softCaps = err == nil && caps == softLeft+softRight
		// A Symbols preset alone doesn't guarantee the client has the 3.008 glyphs.
		m.widgets.enabled = err == nil && graph == "rotate"
		m.curve = err == nil && (graph == "curve" || graph == "rotate")
	}

	if persistent {
		m.dashboard = &state
	}
	switch view {
	case "workspace", "inbox":
	case "agents":
		m.changeView(active)
	case "prs", "cleanup":
		if m.pr.provider == "" {
			return errors.New("configure @orbit-pr-provider to use --prs or --cleanup")
		}
		m.changeView(pulls)
		if view == "cleanup" {
			m.selectPullView(cleanupList)
			m.glide = nil
		}
	default:
		m.changeView(overview)
	}
	if _, err := tea.NewProgram(m).Run(); err != nil {
		return err
	}
	if m.visitRecord != "" {
		if err := state.save("visit", m.visitRecord); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
	for _, a := range m.dispatchableAcks() {
		if msg := a.run()().(result); msg != "Acknowledged" {
			fmt.Fprintln(os.Stderr, msg)
		}
	}
	if m.returning {
		return state.jumpBack()
	}
	if m.jump != "" {
		return state.jump(m.jump)
	}
	return nil
}

type scope struct {
	windows, panes, clients int64
	grouped                 bool
}
type ownershipID [sha256.Size]byte

type pane struct {
	x, y, width, height int
	current, focused    bool
	favorite            bool
	ownership           ownershipID
	cachedPR            string
	rawPath             string
	scope
	mark                                                 marker
	clear                                                receipt
	events                                               []event
	session, window, id                                  string
	sname, wname, index, number, label                   string
	command, path, project, task, activity, state, agent string
	running, claimed                                     bool
	attached, started                                    int64
}

func (p pane) target() string { return p.session + ":" + p.window + "." + p.id }

func (p pane) location() string { return p.sname + " / " + p.wname }

func (p pane) status() string {
	switch p.state {
	case "input":
		return "Input"
	case "blocked":
		return "Blocked"
	case "review":
		return "Review"
	case "done":
		return "Done"
	}
	if p.running {
		return "Working"
	}
	return "Idle"
}

func safe(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, ansi.Strip(s))
}

var ids = regexp.MustCompile("^[0-9]+$")

func validID(s string, prefix byte) bool {
	return len(s) > 1 && s[0] == prefix && ids.MatchString(s[1:])
}

func num(s string) int64 { n, _ := strconv.ParseInt(s, 10, 64); return n }

var fields = []string{"session_id", "window_id", "pane_id", "session_name", "window_name", "window_index", "pane_index", "pane_current_command", "pane_current_path", "@agent_pane_context_project", "@agent_pane_summary", "@agent_pane_activity", "@agent_pane_attention", "@agent_pane_owner", "@agent_pane_context_active", "session_last_attached", "@agent_pane_context_updated_at", "@agent_pane_snooze_until", "@pane_name",
	"@agent_pane_attention_id", "@agent_pane_attention_reason", "@agent_pane_attention_updated_at",
	"@agent_history_0", "@agent_history_1", "@agent_history_2", "@agent_history_3",
	"@agent_history_4", "@agent_history_5", "@agent_history_6", "@agent_history_7",
	"session_windows", "window_panes", "session_attached", "session_grouped", "?pane_active,#{@agent_context_pr},", "@orbit_favorite", "pane_left", "pane_top", "pane_width", "pane_height", "window_active", "pane_active", "@agent_pane_claim_id"}

func init() {
	for i := 0; i < dayBuckets; i++ {
		fields = append(fields, fmt.Sprintf("@agent_day_%d", i))
	}
	fields = append(fields, "@agent_last_clear")
}

// Protect the TSV boundaries before tmux expands free-form fields. The final
// receipt carries its own tab-separated payload, so only remove line breaks there.
func paneFormat() string {
	parts := make([]string, len(fields))
	for i, name := range fields {
		switch name {
		case "pane_current_path":
			// Preserve the actual path for Git and copy, including literal percent signs.
			parts[i] = "#{s/%/%25/;s/\t/%09/;s/\n/%0A/:pane_current_path}"
		case "@agent_last_clear":
			parts[i] = "#{s/\n/ /:" + name + "}"
		default:
			parts[i] = "#{s/[\t\n]/ /:#{" + name + "}}"
		}
	}
	return strings.Join(parts, "\t")
}

var decodePath = strings.NewReplacer("%09", "\t", "%0A", "\n", "%25", "%")

func (p pane) directory() string {
	return first(p.rawPath, p.path)
}

func parse(raw string) []pane {
	return parseAt(raw, time.Now().Unix())
}

func parseAt(raw string, now int64) []pane {
	var panes []pane
	for _, line := range strings.Split(raw, "\n") {
		f := strings.SplitN(line, "\t", len(fields))
		if len(f) != len(fields) || !validID(f[0], '$') || !validID(f[1], '@') || !validID(f[2], '%') {
			continue
		}
		receiptFields := strings.SplitN(f[len(fields)-1], "\t", 3)
		// Older tmux-attention versions only supply the owner. Keep neither token.
		ownership := sha256.Sum256([]byte(f[13] + "\x00" + f[42]))
		rawPath := decodePath.Replace(f[8])
		f[8] = rawPath
		archive := f[len(fields)-1-dayBuckets : len(fields)-1]
		for i := range f[:len(fields)-1-dayBuckets] {
			f[i] = safe(f[i])
		}
		p := pane{
			ownership: ownership,
			session:   f[0], window: f[1], id: f[2], sname: f[3], wname: f[4],
			index: f[5], number: f[6], command: f[7], path: f[8], rawPath: rawPath, project: f[9],
			task: f[10], activity: f[11], state: f[12], claimed: f[13] != "",
			running: f[14] == "1", attached: num(f[15]), started: num(f[16]), label: f[18],
		}
		p.mark = marker{f[19], f[20], num(f[21]), num(f[17])}
		p.scope = scope{num(f[30]), num(f[31]), num(f[32]), f[33] == "1"}
		p.cachedPR = f[34]
		p.favorite = f[35] == "1"
		p.x, p.y = int(num(f[36])), int(num(f[37]))
		p.width, p.height = int(num(f[38])), int(num(f[39]))
		p.current, p.focused = f[40] == "1", f[41] == "1"
		p.events = dayTimeline(f[22:30], archive, now)
		if len(receiptFields) == 3 {
			p.clear = receipt{num(receiptFields[0]), safe(receiptFields[1]), safe(receiptFields[2])}
		}
		p.agent = strings.TrimSuffix(p.command, ".exe")
		switch {
		case strings.HasPrefix(f[13], "claude-") || p.agent == "claude":
			p.agent = "Claude"
		case strings.HasPrefix(f[13], "codex-") || p.agent == "codex":
			p.agent = "Codex"
		}
		panes = append(panes, p)
	}
	sort.SliceStable(panes, func(i, j int) bool {
		a, b := panes[i], panes[j]
		if a.attached != b.attached {
			return a.attached > b.attached
		}
		if a.session != b.session {
			return a.session < b.session
		}
		if a.window != b.window {
			return num(a.index) < num(b.index)
		}
		return num(a.number) < num(b.number)
	})
	return panes
}

// The CLI can be on PATH even when the plugin is not loaded on this server.
// Keep agent views available for marker-only integrations and retained events.
func standaloneServer(loaded bool, panes []pane) bool {
	if loaded {
		return false
	}
	for _, p := range panes {
		if p.hasAgentState() || len(p.events) > 0 || p.clear.at > 0 {
			return false
		}
	}
	return true
}

type snapshot struct {
	standalone bool
	icons      statusIcons
	panes      []pane
	err        error
}

func load() snapshot {
	settings, err := tm("display-message", "-p", "#{?@tmux_attention_tab_icon,1,0}\t#{@fzf_pane_switch_exclude-sessions}\t"+statusFormat)
	loaded, settings, _ := strings.Cut(settings, "\t")
	exclude, icons, _ := strings.Cut(settings, "\t")
	if err != nil {
		return snapshot{err: err}
	}
	args := []string{"list-panes", "-a", "-F", paneFormat()}
	if exclude != "" {
		args = append(args, "-f", "#{?#{m:"+exclude+",#{session_name}},0,1}")
	}
	raw, err := tm(args...)
	panes := parse(raw)
	return snapshot{standalone: standaloneServer(loaded == "1", panes), panes: panes, err: err, icons: parseIcons(icons)}
}
