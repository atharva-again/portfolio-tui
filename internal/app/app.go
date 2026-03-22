package app

import (
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/timer"
	"charm.land/bubbles/v2/viewport"
	lipgloss "charm.land/lipgloss/v2"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"github.com/sahilm/fuzzy"
	"github.com/verma/portfolio-cli/internal/data"
	"github.com/verma/portfolio-cli/internal/screens"
	"github.com/verma/portfolio-cli/internal/styles"
)

func clamp(v, minV, maxV int) int {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

type projectSource []data.Project

func (s projectSource) String(i int) string {
	p := s[i]
	return p.Name + " " + p.Description + " " + strings.Join(p.Tags, " ")
}
func (s projectSource) Len() int { return len(s) }

type blogSource []data.Blog

func (s blogSource) String(i int) string {
	b := s[i]
	return b.Title + " " + b.Description + " " + strings.Join(b.Tags, " ")
}
func (s blogSource) Len() int { return len(s) }

type Options struct {
	Version string
	Verbose bool
}

var (
	keyUp    = key.NewBinding(key.WithKeys("up", "k"))
	keyDown  = key.NewBinding(key.WithKeys("down", "j"))
	keyLeft  = key.NewBinding(key.WithKeys("left", "h"))
	keyRight = key.NewBinding(key.WithKeys("right", "l"))
	keyEnter = key.NewBinding(key.WithKeys("enter"))
	keyQuit  = key.NewBinding(key.WithKeys("q", "ctrl+c"))
	keyHelp  = key.NewBinding(key.WithKeys("?"))
	keySearch = key.NewBinding(key.WithKeys("/"))
	keyPgUp  = key.NewBinding(key.WithKeys("pgup"))
	keyPgDn  = key.NewBinding(key.WithKeys("pgdown"))
	keyHome  = key.NewBinding(key.WithKeys("home"))
	keyEnd   = key.NewBinding(key.WithKeys("end"))
	keyBack  = key.NewBinding(key.WithKeys("esc"))
)

type keyMap struct {
	screen data.Screen
}

func (k keyMap) ShortHelp() []key.Binding {
	switch k.screen {
	case data.ScreenHome:
		return []key.Binding{keyUp, keyDown, keyEnter, keyQuit, keyHelp}
	case data.ScreenProjects, data.ScreenBlogs:
		return []key.Binding{keyUp, keyDown, keyRight, keyLeft, keySearch, keyQuit}
	case data.ScreenProjectDetail, data.ScreenBlogDetail:
		return []key.Binding{keyUp, keyDown, keyLeft, keyHelp, keyQuit}
	case data.ScreenContact:
		return []key.Binding{keyEnter, keyBack, keyQuit}
	default:
		return []key.Binding{keyLeft, keyQuit, keyHelp}
	}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{k.ShortHelp()}
}

type model struct {
	screen          data.Screen
	cursor          int
	homeCursor      int
	width           int
	height          int
	ready           bool
	loading         bool
	projectList     list.Model
	blogList        list.Model
	vp              viewport.Model
	contact         data.Contact
	form            huh.Model
	formConcrete    *huh.Form
	contactFormDone bool
	formCompleted   bool
	darkBG          bool
	showHelp        bool
	searching       bool
	searchQuery     string
	spinner         spinner.Model
	help            help.Model
	skillProgress   *progress.Model
	searchInput     textinput.Model
	readTimer       timer.Model
}

type cardDelegate struct {
	selectedStyle lipgloss.Style
	normalStyle   lipgloss.Style
	height        int
}

func newCardDelegate() cardDelegate {
	return cardDelegate{
		selectedStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(styles.ColorPurple.Dark).
			Padding(0, 1),
		normalStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(styles.ColorBorder.Dark).
			Padding(0, 1),
		height: 7,
	}
}

func (d cardDelegate) Height() int      { return d.height }
func (d cardDelegate) Spacing() int     { return 1 }
func (d cardDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d cardDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	selected := index == m.Index()
	var s lipgloss.Style
	if selected {
		s = d.selectedStyle
	} else {
		s = d.normalStyle
	}

	var content string
	switch v := item.(type) {
	case data.ProjectItem:
		content = renderProjectItem(v, selected, m.Width()-4)
	case data.BlogItem:
		content = renderBlogItem(v, selected, m.Width()-4)
	}
	fmt.Fprint(w, s.Width(m.Width()-2).Render(content))
}

func renderProjectItem(p data.ProjectItem, selected bool, width int) string {
	var badge string
	switch p.Project.Status {
	case "active":
		badge = styles.Default.BadgeGreen.Render(" active ")
	case "archived":
		badge = styles.Default.BadgeYellow.Render(" archived ")
	default:
		badge = styles.Default.Badge.Render(" " + p.Project.Status + " ")
	}

	star := ""
	if p.Project.Featured {
		star = styles.Default.Selected.Render("★ ")
	}

	title := star + styles.Default.Title.Render(p.Project.Name)
	if selected {
		title = styles.Default.Selected.Render("▶ ") + title
	}

	desc := lipgloss.NewStyle().Width(width).Render(
		lipgloss.NewStyle().MaxWidth(width).Render(p.Project.Description),
	)

	tags := ""
	for _, t := range p.Project.Tags {
		tags += styles.Default.Muted.Render("#"+t) + " "
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Top,
			title, " ", styles.Default.Muted.Render(p.Project.Year), " ", badge,
		),
		desc,
		styles.Default.Muted.Render(tags),
	)
}

func renderBlogItem(b data.BlogItem, selected bool, width int) string {
	star := ""
	if b.Blog.Featured {
		star = styles.Default.Selected.Render("★ ")
	}

	title := star + styles.Default.Title.Render(b.Blog.Title)
	if selected {
		title = styles.Default.Selected.Render("▶ ") + title
	}

	desc := lipgloss.NewStyle().Width(width).Render(
		lipgloss.NewStyle().MaxWidth(width).Render(b.Blog.Description),
	)

	tags := ""
	for _, t := range b.Blog.Tags {
		tags += styles.Default.Muted.Render("#"+t) + " "
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Top,
			title, " ", styles.Default.Muted.Render(b.Blog.Date),
		),
		desc,
		styles.Default.Muted.Render(tags),
	)
}

func newCardList(title string, items []list.Item, width, height int) list.Model {
	d := newCardDelegate()
	l := list.New(items, d, width, height)
	l.Title = title
	l.SetShowTitle(false)
	l.SetShowStatusBar(true)
	l.SetShowPagination(true)
	l.SetShowHelp(false)
	l.SetFilteringEnabled(false)
	l.DisableQuitKeybindings()
	l.Styles = list.DefaultStyles(true)
	return l
}

func New(opts Options) model {
	slog.Debug("initializing app model", "version", opts.Version)

	projectItems := make([]list.Item, len(data.Projects()))
	for i, p := range data.Projects() {
		projectItems[i] = data.ProjectItem{Project: p}
	}

	blogItems := make([]list.Item, len(data.Blogs()))
	for i, b := range data.Blogs() {
		blogItems[i] = data.BlogItem{Blog: b}
	}

	sp := spinner.New()
	sp.Style = lipgloss.NewStyle().Foreground(styles.ColorPurple.Dark)

	ti := textinput.New()
	ti.Placeholder = "Search..."
	ti.SetStyles(textinput.DefaultStyles(true))
	ti.Focus()

	skills := data.Skills()
	var progBar *progress.Model
	if len(skills) > 0 {
		p := progress.New(progress.WithDefaultBlend())
		progBar = &p
	}

	m := model{
		screen:        data.ScreenHome,
		homeCursor:    0,
		contactFormDone: false,
		formCompleted: false,
		darkBG:        true,
		projectList:   newCardList("Projects", projectItems, 80, 24),
		blogList:      newCardList("Blogs", blogItems, 80, 24),
		spinner:       sp,
		help:          help.New(),
		searchInput:   ti,
		skillProgress: progBar,
		readTimer:     timer.New(0, timer.WithInterval(time.Second)),
	}
	m.initForm()
	return m
}

func (m *model) initForm() {
	f := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Your name").
				Prompt(">").
				Value(&m.contact.Name),
		),
		huh.NewGroup(
			huh.NewInput().
				Title("Email address").
				Prompt(">").
				Value(&m.contact.Email),
		),
		huh.NewGroup(
			huh.NewText().
				Title("Message").
				CharLimit(500).
				Value(&m.contact.Message),
		),
	)
	m.form = f
	m.formConcrete = f
	m.formCompleted = false
}

func (m model) navPath() []string {
	switch m.screen {
	case data.ScreenProjectDetail:
		projects := data.Projects()
		if m.cursor >= 0 && m.cursor < len(projects) {
			return []string{"Projects", projects[m.cursor].Name}
		}
		return []string{"Projects", "Unknown"}
	case data.ScreenBlogDetail:
		blogs := data.Blogs()
		if m.cursor >= 0 && m.cursor < len(blogs) {
			return []string{"Blogs", blogs[m.cursor].Title}
		}
		return []string{"Blogs", "Unknown"}
	default:
		return []string{}
	}
}

func (m model) footerHint() string {
	switch m.screen {
	case data.ScreenHome:
		return "↑↓ scroll · p projects · b blogs · q quit · ? help"
	case data.ScreenAbout:
		return "← back to home · → projects · q quit · ? help"
	case data.ScreenProjects:
		return "← back · ↓↑ navigate · → open detail · / search · q quit"
	case data.ScreenProjectDetail:
		return "← back · ↑↓ scroll · g top · G bottom · ? help"
	case data.ScreenSkills:
		return "← back to projects · → blogs · q quit"
	case data.ScreenBlogs:
		return "← back to skills · ↓↑ navigate · → read · / search · q quit"
	case data.ScreenBlogDetail:
		return "← back · ↑↓ scroll · g top · G bottom · ? help"
	case data.ScreenContact:
		return "tab next · enter submit · ← back · q quit"
	default:
		return ""
	}
}

func (m model) Init() tea.Cmd {
	m.loading = true
	return tea.Batch(tea.RequestBackgroundColor, m.form.Init(), m.spinner.Tick)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.BackgroundColorMsg:
		m.darkBG = msg.IsDark()
		styles.Default = styles.NewTheme(m.darkBG)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.loading = false

		contentHeight := m.contentHeight()
		m.projectList.SetSize(m.width, contentHeight)
		m.blogList.SetSize(m.width, contentHeight)
		m.help.SetWidth(m.width)

		if !m.ready {
			m.vp = viewport.New(
				viewport.WithWidth(msg.Width),
				viewport.WithHeight(contentHeight),
			)
			m.ready = true
		} else {
			m.vp.SetWidth(msg.Width)
			m.vp.SetHeight(contentHeight)
		}

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case tea.KeyPressMsg:
		key := msg.String()
		if key == "q" || key == "ctrl+c" {
			if key == "ctrl+c" || (!m.searching && m.screen != data.ScreenContact) {
				return m, tea.Quit
			}
		}

		if key == "esc" {
			if m.searching {
				m.searching = false
				m.searchQuery = ""
				return m, nil
			}
			if m.showHelp {
				m.showHelp = false
				return m, nil
			}
		}

		if key == "?" && m.screen != data.ScreenContact && !m.searching {
			m.showHelp = !m.showHelp
			return m, nil
		}

		if key == "/" && (m.screen == data.ScreenProjects || m.screen == data.ScreenBlogs) && !m.searching && !m.showHelp {
			m.searching = true
			m.searchQuery = ""
			return m, nil
		}

		if m.searching {
			if key == "backspace" || key == "ctrl+h" {
				if len(m.searchQuery) > 0 {
					m.searchQuery = m.searchQuery[:len(m.searchQuery)-1]
				}
			} else if len(key) == 1 && key != "/" {
				m.searchQuery += key
			} else if key == "enter" {
				m.searching = false
			}
			return m, nil
		}

		if m.showHelp {
			m.showHelp = false
			return m, nil
		}

		switch m.screen {
		case data.ScreenProjects:
			var cmd tea.Cmd
			m.projectList, cmd = m.projectList.Update(msg)
			switch key {
			case "right", "l", "enter":
				m.navigateForward()
			case "left", "h":
				m.navigateBack()
			}
			return m, cmd
		case data.ScreenBlogs:
			var cmd tea.Cmd
			m.blogList, cmd = m.blogList.Update(msg)
			switch key {
			case "right", "l", "enter":
				m.navigateForward()
			case "left", "h":
				m.navigateBack()
			}
			return m, cmd
		}

		if (m.isDetailScreen() || m.screen == data.ScreenHome) && m.ready {
			switch key {
			case "up", "k", "down", "j", "pgup", "pgdown", "home", "end":
				var cmd tea.Cmd
				m.vp, cmd = m.vp.Update(msg)
				return m, cmd
			}
		}

		if m.screen == data.ScreenContact && !m.formCompleted {
			form, cmd := m.form.Update(msg)
			m.form = form
			if m.formConcrete != nil && m.formConcrete.State == huh.StateCompleted {
				m.formCompleted = true
				m.contactFormDone = true
			}
			return m, cmd
		}
		m.handleKey(key, msg)

	default:
		if m.screen == data.ScreenContact && !m.formCompleted {
			form, cmd := m.form.Update(msg)
			m.form = form
			return m, cmd
		}
	}
	return m, nil
}

func (m model) isDetailScreen() bool {
	return m.screen == data.ScreenProjectDetail || m.screen == data.ScreenBlogDetail
}

func (m model) contentHeight() int {
	headerStr := screens.Header(m.screen, m.width, m.navPath())
	footerStr := screens.Footer(m.screen, m.width, m.footerHint())
	return m.height - lipgloss.Height(headerStr) - lipgloss.Height(footerStr)
}

func (m *model) handleKey(key string, _ tea.KeyPressMsg) {
	if m.screen == data.ScreenHome {
		switch key {
		case "right", "l", "enter", "p":
			m.screen = data.ScreenProjects
			if m.ready {
				m.vp.GotoTop()
			}
		case "b":
			m.screen = data.ScreenBlogs
			if m.ready {
				m.vp.GotoTop()
			}
		}
		return
	}

	switch key {
	case "left", "h":
		m.navigateBack()
	case "right", "l", "enter":
		if m.screen != data.ScreenContact || m.contactFormDone {
			m.navigateForward()
		}
	case "up", "k":
		m.cursorUp()
	case "down", "j":
		m.cursorDown()
	}
}

func (m *model) navigateBack() {
	switch m.screen {
	case data.ScreenAbout, data.ScreenSkills, data.ScreenBlogs, data.ScreenContact, data.ScreenProjects:
		m.screen = data.ScreenHome
		m.homeCursor = 0
		m.cursor = 0
	case data.ScreenProjectDetail:
		m.screen = data.ScreenProjects
	case data.ScreenBlogDetail:
		m.screen = data.ScreenBlogs
	}
	m.searching = false
	m.searchQuery = ""
	if m.ready {
		m.vp.GotoTop()
	}
}

func (m *model) navigateForward() {
	switch m.screen {
	case data.ScreenHome:
		m.screen = data.ScreenAbout
	case data.ScreenAbout:
		m.screen = data.ScreenProjects
	case data.ScreenProjects:
		m.cursor = m.projectList.Index()
		m.screen = data.ScreenProjectDetail
	case data.ScreenProjectDetail:
		m.screen = data.ScreenSkills
		m.cursor = 0
	case data.ScreenSkills:
		m.screen = data.ScreenBlogs
		m.cursor = 0
	case data.ScreenBlogs:
		m.cursor = m.blogList.Index()
		m.screen = data.ScreenBlogDetail
	case data.ScreenBlogDetail:
		m.screen = data.ScreenContact
		m.contactFormDone = false
		m.initForm()
		m.cursor = 0
	}
	m.searching = false
	m.searchQuery = ""
	if m.ready {
		m.vp.GotoTop()
	}
}

func (m *model) cursorUp() {
	if m.cursor > 0 {
		m.cursor--
	}
}

func (m *model) cursorDown() {
	if m.cursor < m.maxCursor() {
		m.cursor++
	}
}

func (m model) maxCursor() int {
	switch m.screen {
	case data.ScreenSkills:
		return len(data.Skills()) - 1
	}
	return 0
}

func (m model) View() tea.View {
	if m.screen == -1 {
		return tea.NewView("")
	}

	v := tea.NewView("")
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion

	if !m.ready || m.width == 0 {
		if m.loading {
			v.SetContent(lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
				m.spinner.View()+" Loading portfolio..."))
		} else {
			v.SetContent(styles.Default.Muted.Render("  initializing..."))
		}
		return v
	}

	if m.width < 60 || m.height < 15 {
		msg := fmt.Sprintf("\n    Terminal window too small\n    Please resize to at least 60x15\n\n    Current: %dx%d", m.width, m.height)
		box := styles.Default.Box.BorderForeground(styles.Default.BadgeRed.GetBackground()).Render(msg)
		v.SetContent(lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, box))
		return v
	}

	if m.showHelp {
		km := keyMap{screen: m.screen}
		helpView := m.help.View(km)
		v.SetContent(lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
			styles.Default.Box.Width(clamp(m.width-8, 40, 60)).Render(helpView)))
		return v
	}

	headerStr := screens.Header(m.screen, m.width, m.navPath())
	footerStr := screens.Footer(m.screen, m.width, m.footerHint())

	var appStr string

	switch m.screen {
	case data.ScreenProjects:
		m.projectList.SetSize(m.width, m.height-lipgloss.Height(headerStr)-lipgloss.Height(footerStr))
		appStr = lipgloss.JoinVertical(lipgloss.Left,
			headerStr,
			m.listWithSearchBar(m.projectList),
			footerStr,
		)
	case data.ScreenBlogs:
		m.blogList.SetSize(m.width, m.height-lipgloss.Height(headerStr)-lipgloss.Height(footerStr))
		appStr = lipgloss.JoinVertical(lipgloss.Left,
			headerStr,
			m.listWithSearchBar(m.blogList),
			footerStr,
		)
	case data.ScreenProjectDetail:
		projects := data.Projects()
		scrollable := ""
		if m.cursor >= 0 && m.cursor < len(projects) {
			scrollable = screens.ProjectDetail(projects[m.cursor], m.width)
		}
		if scrollable == "" {
			scrollable = styles.Default.Muted.Render("  nothing to display")
		}
		m.vp.SetContent(scrollable)
		appStr = lipgloss.JoinVertical(lipgloss.Left,
			headerStr,
			m.vp.View(),
			footerStr,
		)
	case data.ScreenBlogDetail:
		blogs := data.Blogs()
		scrollable := ""
		if m.cursor >= 0 && m.cursor < len(blogs) {
			scrollable = screens.BlogDetail(blogs[m.cursor], m.width)
		}
		if scrollable == "" {
			scrollable = styles.Default.Muted.Render("  nothing to display")
		}
		m.vp.SetContent(scrollable)
		appStr = lipgloss.JoinVertical(lipgloss.Left,
			headerStr,
			m.vp.View(),
			footerStr,
		)
	default:
		contentHeight := m.height - lipgloss.Height(headerStr) - lipgloss.Height(footerStr)
		content := m.staticContent(contentHeight)
		appStr = lipgloss.JoinVertical(lipgloss.Left,
			headerStr,
			content,
			footerStr,
		)
	}

	v.SetContent(appStr)
	return v
}

func (m model) listWithSearchBar(l list.Model) string {
	if m.searching {
		searchBar := styles.Default.Muted.Render("[ / ") +
			styles.Default.Selected.Render(m.searchQuery) +
			styles.Default.Muted.Render(" ]")
		bar := lipgloss.NewStyle().Width(m.width).Align(lipgloss.Center).Render(searchBar)
		filtered := m.getFilteredList()
		filteredList := list.New(filtered, newCardDelegate(), m.width, m.height-6)
		filteredList.SetShowTitle(false)
		filteredList.SetShowStatusBar(false)
		filteredList.SetShowPagination(false)
		filteredList.SetShowHelp(false)
		filteredList.SetFilteringEnabled(false)
		filteredList.DisableQuitKeybindings()
		return bar + "\n" + filteredList.View()
	}
	return l.View()
}

func (m model) getFilteredList() []list.Item {
	q := m.searchQuery
	var items []list.Item
	switch m.screen {
	case data.ScreenProjects:
		projects := data.Projects()
		matches := fuzzy.FindFrom(q, projectSource(projects))
		for _, match := range matches {
			items = append(items, data.ProjectItem{Project: projects[match.Index]})
		}
	case data.ScreenBlogs:
		blogs := data.Blogs()
		matches := fuzzy.FindFrom(q, blogSource(blogs))
		for _, match := range matches {
			items = append(items, data.BlogItem{Blog: blogs[match.Index]})
		}
	}
	return items
}

func (m model) staticContent(contentHeight int) string {
	switch m.screen {
	case data.ScreenHome:
		return screens.Home(m.width, contentHeight, m.homeCursor)
	case data.ScreenAbout:
		return screens.About(data.Bio(), data.Social(), m.width)
	case data.ScreenSkills:
		return screens.Skills(data.Skills(), m.width)
	case data.ScreenContact:
		if m.contactFormDone {
			return screens.ContactDone(m.contact, m.width)
		}
		return screens.ContactForm(m.form.View(), m.width)
	}
	return ""
}

var _ tea.Model = model{}
