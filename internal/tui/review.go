package tui

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/torreirow/worshiptools/internal/api"
	"github.com/torreirow/worshiptools/internal/model"
	"github.com/torreirow/worshiptools/internal/roster"
	"github.com/torreirow/worshiptools/internal/upload"
)

const mappingFile = "mapping.json"

type reviewMode int

const (
	modePath reviewMode = iota
	modeLoading
	modeReview
	modeConfirm
	modeExecuting
	modeDone
	modeCreateTemplate
	modeCreateConfirm
	modeCreateExecuting
)

type reviewScreen struct {
	deps  Deps
	mode  reviewMode
	input textinput.Model
	err   error

	plan     *upload.Plan
	approved []bool
	cursor   int
	result   *upload.ExecResult
	notice   string

	// kept for creating missing services and re-planning
	entries  []roster.Entry
	members  map[string]string
	roles    map[string]map[string]string
	services []model.Service
	tmpl     int // cursor in the template picker
}

type reviewLoadedMsg struct {
	plan     *upload.Plan
	entries  []roster.Entry
	members  map[string]string
	roles    map[string]map[string]string
	services []model.Service
	notice   string
	err      error
}

type reviewExecutedMsg struct{ result *upload.ExecResult }

func newReviewScreen(d Deps) Screen {
	in := textinput.New()
	in.Placeholder = "pad naar rooster .xlsx of .json (bijv. Sprekersrooster EGH.xlsx)"
	in.Focus()
	in.CharLimit = 512
	return reviewScreen{deps: d, mode: modePath, input: in}
}

func (s reviewScreen) Title() string   { return "Rooster uploaden" }
func (s reviewScreen) NeedsAuth() bool { return true }
func (s reviewScreen) Init() tea.Cmd   { return textinput.Blink }

func (s reviewScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	switch msg := msg.(type) {
	case reviewLoadedMsg:
		s.mode = modeReview
		if msg.err != nil {
			s.err = msg.err
			s.mode = modePath
			return s, nil
		}
		s.plan = msg.plan
		s.entries, s.members, s.roles, s.services = msg.entries, msg.members, msg.roles, msg.services
		s.notice = msg.notice
		s.approved = make([]bool, len(s.plan.Items))
		for i, it := range s.plan.Items {
			s.approved[i] = it.OK() // pre-approve only clean items
		}
		return s, nil
	case reviewExecutedMsg:
		s.mode = modeDone
		s.result = msg.result
		return s, nil
	case tea.KeyMsg:
		return s.handleKey(msg)
	}
	// forward other messages to the text input while on the path screen
	if s.mode == modePath {
		var cmd tea.Cmd
		s.input, cmd = s.input.Update(msg)
		return s, cmd
	}
	return s, nil
}

func (s reviewScreen) handleKey(msg tea.KeyMsg) (Screen, tea.Cmd) {
	switch s.mode {
	case modePath:
		if msg.Type == tea.KeyEnter {
			return s.loadFile()
		}
		var cmd tea.Cmd
		s.input, cmd = s.input.Update(msg)
		return s, cmd

	case modeReview:
		switch msg.String() {
		case "up", "k":
			if s.cursor > 0 {
				s.cursor--
			}
		case "down", "j":
			if s.cursor < len(s.plan.Items)-1 {
				s.cursor++
			}
		case " ":
			if len(s.approved) > 0 {
				s.approved[s.cursor] = !s.approved[s.cursor]
			}
		case "a":
			for i, it := range s.plan.Items {
				s.approved[i] = it.OK()
			}
		case "c":
			if s.missingCount() > 0 && len(s.services) > 0 {
				s.notice = ""
				s.tmpl = 0
				s.mode = modeCreateTemplate
			}
		case "x":
			s.mode = modeConfirm
		}
		return s, nil

	case modeConfirm:
		switch msg.String() {
		case "y":
			s.mode = modeExecuting
			return s, executeCmd(s.deps, s.plan, s.approved)
		case "n":
			s.mode = modeReview
		}
		return s, nil

	case modeCreateTemplate:
		switch msg.String() {
		case "up", "k":
			if s.tmpl > 0 {
				s.tmpl--
			}
		case "down", "j":
			if s.tmpl < len(s.services)-1 {
				s.tmpl++
			}
		case "enter":
			s.mode = modeCreateConfirm
		}
		return s, nil

	case modeCreateConfirm:
		switch msg.String() {
		case "y":
			s.mode = modeCreateExecuting
			return s, createMissingCmd(s.deps, s.entries, s.members, s.roles, s.services, s.services[s.tmpl].ID)
		case "n":
			s.mode = modeReview
		}
		return s, nil
	}
	return s, nil
}

// missingCount is the number of entries without a resolved service.
func (s reviewScreen) missingCount() int {
	n := 0
	for _, e := range s.entries {
		if !hasService(e) {
			n++
		}
	}
	return n
}

func (s reviewScreen) loadFile() (Screen, tea.Cmd) {
	path := strings.TrimSpace(s.input.Value())
	if path == "" {
		s.err = fmt.Errorf("geef een bestandspad op")
		return s, nil
	}
	if _, err := os.Stat(path); err != nil {
		s.err = err
		return s, nil
	}
	s.err = nil
	s.mode = modeLoading
	return s, loadRoster(s.deps, path)
}

// loadRoster loads members + roles, obtains the roster entries from either an
// .xlsx (converted inline) or a .json file, and builds the review plan.
func loadRoster(deps Deps, path string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		members, err := deps.API.ListMembers(ctx)
		if err != nil {
			return reviewLoadedMsg{err: err}
		}
		roleInfo, err := deps.API.Roles(ctx)
		if err != nil {
			return reviewLoadedMsg{err: err}
		}

		services, err := deps.API.ListServices(ctx)
		if err != nil {
			return reviewLoadedMsg{err: err}
		}

		var entries []roster.Entry
		if strings.EqualFold(filepath.Ext(path), ".xlsx") {
			entries, err = convertXLSX(path, members, services)
		} else {
			entries, err = readRosterJSON(path)
			if err == nil {
				resolveServiceIDs(entries, buildServiceMap(services))
			}
		}
		if err != nil {
			return reviewLoadedMsg{err: err}
		}
		mem := memberLookup(members)
		roles := roleLookup(roleInfo)
		return reviewLoadedMsg{
			plan:     upload.BuildPlan(entries, mem, roles),
			entries:  entries,
			members:  mem,
			roles:    roles,
			services: services,
		}
	}
}

func hasService(e roster.Entry) bool {
	return e.ServiceID != nil && *e.ServiceID != ""
}

// resolveServiceIDs fills in a service id for entries that lack one, matching
// the entry date against the service map.
func resolveServiceIDs(entries []roster.Entry, svcMap map[string][]roster.ServiceRef) {
	for i := range entries {
		if hasService(entries[i]) {
			continue
		}
		if cands := svcMap[entries[i].Date]; len(cands) > 0 {
			id := cands[0].ID
			entries[i].ServiceID = &id
		}
	}
}

// createMissingCmd creates a service for every entry that still lacks one (from
// the chosen template, using the entry's own name + notes), then re-resolves and
// re-plans so the newly created services are picked up.
func createMissingCmd(deps Deps, entries []roster.Entry, mem map[string]string, roles map[string]map[string]string, services []model.Service, templateID string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
		defer cancel()

		svcMap := buildServiceMap(services)
		var errs []string
		for i := range entries {
			if hasService(entries[i]) || len(svcMap[entries[i].Date]) > 0 {
				continue
			}
			id, err := deps.Firestore.CreateService(ctx, templateID, entries[i].Date, entries[i].ServiceName, entries[i].Notes)
			if err != nil {
				errs = append(errs, entries[i].Date+": "+err.Error())
				continue
			}
			svcMap[entries[i].Date] = []roster.ServiceRef{{ID: id, Name: entries[i].ServiceName}}
		}
		resolveServiceIDs(entries, svcMap)

		notice := ""
		if len(errs) > 0 {
			notice = fmt.Sprintf("%d dienst(en) konden niet worden aangemaakt: %s", len(errs), strings.Join(errs, "; "))
		}
		return reviewLoadedMsg{
			plan:     upload.BuildPlan(entries, mem, roles),
			entries:  entries,
			members:  mem,
			roles:    roles,
			services: services,
			notice:   notice,
		}
	}
}

func readRosterJSON(path string) ([]roster.Entry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var entries []roster.Entry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("ongeldige rooster-JSON: %w", err)
	}
	return entries, nil
}

// convertXLSX converts a roster workbook to entries using mapping.json, the
// member list (name validation) and the upcoming services (service_id lookup).
// It uses the default sheet ("Rooster <jaar>") and today onwards.
func convertXLSX(path string, members []model.Member, services []model.Service) ([]roster.Entry, error) {
	mapping, err := roster.LoadMapping(mappingFile)
	if err != nil {
		return nil, err
	}
	wb, err := roster.OpenWorkbook(path)
	if err != nil {
		return nil, err
	}
	defer wb.Close()

	names := make([]string, len(members))
	for i, m := range members {
		names[i] = m.Name()
	}
	res, err := wb.Convert(mapping, roster.Options{
		MemberNames: names,
		ServiceMap:  buildServiceMap(services),
	})
	if err != nil {
		return nil, err
	}
	return res.Entries, nil
}

func buildServiceMap(services []model.Service) map[string][]roster.ServiceRef {
	m := map[string][]roster.ServiceRef{}
	for _, s := range services {
		if len(s.Times) == 0 {
			continue
		}
		d := s.Times[0]
		if len(d) >= 10 {
			d = d[:10]
		}
		m[d] = append(m[d], roster.ServiceRef{ID: s.ID, Name: s.Name})
	}
	return m
}

func memberLookup(members []model.Member) map[string]string {
	mem := make(map[string]string, len(members))
	for _, m := range members {
		if n := m.Name(); n != "" {
			if _, dup := mem[n]; !dup {
				mem[n] = m.ID
			}
		}
	}
	return mem
}

func roleLookup(roleInfo map[string]api.RoleInfo) map[string]map[string]string {
	roles := map[string]map[string]string{}
	for id, ri := range roleInfo {
		if roles[ri.Team] == nil {
			roles[ri.Team] = map[string]string{}
		}
		roles[ri.Team][ri.Role] = id
	}
	return roles
}

func executeCmd(deps Deps, plan *upload.Plan, approved []bool) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		res := upload.Execute(ctx, plan, func(i int) bool { return i < len(approved) && approved[i] },
			deps.API, deps.Firestore, upload.ExecOptions{WriteMetadata: true, Existing: deps.Firestore})
		return reviewExecutedMsg{result: res}
	}
}

func (s reviewScreen) countApproved() (items, assignments int) {
	for i, ap := range s.approved {
		if !ap {
			continue
		}
		items++
		for _, a := range s.plan.Items[i].Assignments {
			if a.RoleID == "" {
				continue
			}
			for _, p := range a.People {
				if p.ID != "" {
					assignments++
				}
			}
		}
	}
	return
}

func (s reviewScreen) View() string {
	switch s.mode {
	case modePath:
		v := "Pad naar rooster (.xlsx wordt omgezet met mapping.json; of een kant-en-klare .json):\n\n" + s.input.View()
		if s.err != nil {
			v += "\n\n" + statusStyle.Render("Fout: "+s.err.Error())
		}
		return v + "\n\n" + hintStyle.Render("enter: laden")
	case modeLoading:
		return "Rooster laden en omzetten…"
	case modeReview:
		return s.reviewView()
	case modeConfirm:
		items, asg := s.countApproved()
		warn := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196"))
		return warn.Render("LIVE SCHRIJFACTIE") + "\n\n" +
			fmt.Sprintf("%d goedgekeurde dienst(en), ~%d toewijzing(en) naar WorshipTools\n(plus naam/notities per dienst).\nBestaande persoon+rol-toewijzingen worden overgeslagen, zodat hun\naccepted/declined-status behouden blijft.\n\n", items, asg) +
			hintStyle.Render("y: uitvoeren (schrijft live)   n: annuleren")
	case modeExecuting:
		return "Uitvoeren…"
	case modeDone:
		return s.doneView()
	case modeCreateTemplate:
		return s.templatePickView()
	case modeCreateConfirm:
		warn := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196"))
		return warn.Render("LIVE SCHRIJFACTIE") + "\n\n" +
			fmt.Sprintf("%d ontbrekende dienst(en) aanmaken uit template %q\n(datum + naam/notities uit het rooster, 10:00).\n\n", s.missingCount(), s.services[s.tmpl].Name) +
			hintStyle.Render("y: aanmaken (schrijft live)   n: terug")
	case modeCreateExecuting:
		return "Ontbrekende diensten aanmaken…"
	}
	return ""
}

func (s reviewScreen) templatePickView() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%d dienst(en) bestaan nog niet. Kies een template om ze aan te maken:\n\n", s.missingCount())
	for i, svc := range s.services {
		line := fmt.Sprintf("%s  %s", formatServiceDate(svc), svc.Name)
		if i == s.tmpl {
			line = cursorStyle.Render("> " + line)
		} else {
			line = "  " + line
		}
		b.WriteString(line + "\n")
	}
	return b.String() + "\n" + hintStyle.Render("↑/↓: kies   enter: verder")
}

// itemFlag renders the per-item status label.
func itemFlag(it upload.ItemPlan) string {
	red := lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	yellow := lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	switch {
	case it.OK():
		return statusStyle.Render("ok")
	case it.MissingService && len(it.Issues) == 0:
		return yellow.Render("dienst bestaat nog niet")
	case it.MissingService:
		return red.Render(fmt.Sprintf("dienst bestaat nog niet, %d probleem", len(it.Issues)))
	default:
		return red.Render(fmt.Sprintf("%d probleem", len(it.Issues)))
	}
}

func (s reviewScreen) reviewView() string {
	var b strings.Builder
	hint := "space: aan/uit, a: alle foutloze, x: uitvoeren"
	if s.missingCount() > 0 && len(s.services) > 0 {
		hint += ", c: ontbrekende diensten aanmaken"
	}
	fmt.Fprintf(&b, "%d dienst(en). %s\n", len(s.plan.Items), hint)
	if s.notice != "" {
		b.WriteString(statusStyle.Render(s.notice) + "\n")
	}
	b.WriteString("\n")
	for i, it := range s.plan.Items {
		box := "[ ]"
		if s.approved[i] {
			box = "[x]"
		}
		line := fmt.Sprintf("%s %s  %s  %s", box, it.Date, it.ServiceName, itemFlag(it))
		if i == s.cursor {
			line = cursorStyle.Render("> " + line)
		} else {
			line = "  " + line
		}
		b.WriteString(line + "\n")
		if i == s.cursor && !it.OK() {
			if it.MissingService {
				b.WriteString(statusStyle.Render("      - dienst bestaat nog niet — maak 'm aan met [c]") + "\n")
			}
			for _, iss := range it.Issues {
				b.WriteString(statusStyle.Render("      - "+iss) + "\n")
			}
		}
	}
	return b.String()
}

func (s reviewScreen) doneView() string {
	r := s.result
	var b strings.Builder
	fmt.Fprintf(&b, "Klaar: %d toegewezen, %d al aanwezig (overgeslagen), %d fout(en), %d dienst(en) overgeslagen.\n\n", r.TotalAssigned, r.TotalSkippedExisting, r.TotalErrors, r.Skipped)
	for _, it := range r.Items {
		if it.Skipped {
			continue
		}
		fmt.Fprintf(&b, "  %s: %d toegewezen", it.ServiceID, it.Assigned)
		if it.SkippedExisting > 0 {
			fmt.Fprintf(&b, ", %d al aanwezig", it.SkippedExisting)
		}
		if len(it.Errors) > 0 {
			fmt.Fprintf(&b, ", %d fout(en)", len(it.Errors))
		}
		b.WriteString("\n")
		for _, e := range it.Errors {
			b.WriteString(statusStyle.Render("      "+e) + "\n")
		}
	}
	return b.String()
}

func init() {
	Register(Factory{Name: "Rooster uploaden (review + dry-run)", New: newReviewScreen})
}
