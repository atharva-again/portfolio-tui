package screens

import (
	"fmt"
	"strings"

	"charm.land/glamour/v2"
	lipgloss "charm.land/lipgloss/v2"
	"github.com/verma/portfolio-cli/internal/data"
	"github.com/verma/portfolio-cli/internal/styles"
)

func renderMarkdown(content string, width int) string {
	r, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle("dracula"),
		glamour.WithWordWrap(clamp(width-4, 40, 100)),
	)
	if err != nil {
		return content
	}
	rendered, err := r.Render(content)
	if err != nil {
		return content
	}
	return rendered
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func clamp(v, minV, maxV int) int {
	return min(maxV, max(minV, v))
}

func Header(screen data.Screen, width int, path []string) string {
	title := ""
	switch screen {
	case data.ScreenHome:
		title = "Home"
	case data.ScreenAbout:
		title = "About"
	case data.ScreenProjects:
		title = "Projects"
	case data.ScreenProjectDetail:
		title = "Project Details"
	case data.ScreenSkills:
		title = "Skills"
	case data.ScreenBlogs:
		title = "Writings"
	case data.ScreenBlogDetail:
		title = "Article"
	case data.ScreenContact:
		title = "Contact"
	}

	var content string
	if len(path) > 0 {
		var parts []string
		parts = append(parts, styles.Default.Link.Render("Home"))
		for _, p := range path {
			parts = append(parts, styles.Default.Muted.Render(" / "))
			parts = append(parts, styles.Default.Link.Render(p))
		}
		content = lipgloss.JoinHorizontal(lipgloss.Top, parts...)
	} else {
		content = styles.Default.Title.Render(fmt.Sprintf(" %s ", title))
	}
	
	return lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(content)
}

func Footer(screen data.Screen, width int, hint string) string {
	return lipgloss.NewStyle().
		Width(width).
		Align(lipgloss.Center).
		MarginTop(1).
		Render(styles.Default.Footer.Render(hint))
}

func Home(width int, height int, cursor int) string {
	contentWidth := clamp(width-8, 40, 100)
	var sections []string

	nameStr := styles.Default.Title.Render(data.Name())
	bioStr := lipgloss.NewStyle().Width(contentWidth).Render(
		styles.Default.Muted.Render(data.Bio()),
	)
	socials := data.Social()
	socialOrder := []string{"github", "linkedin", "x", "medium", "email"}
	var socialLinks []string
	for _, key := range socialOrder {
		if _, ok := socials[key]; ok {
			socialLinks = append(socialLinks, styles.Default.Link.Render(key))
		}
	}
	socialStr := lipgloss.JoinHorizontal(lipgloss.Center, socialLinks...)
	heroSection := lipgloss.JoinVertical(lipgloss.Left,
		nameStr,
		"",
		bioStr,
		"",
		socialStr,
	)
	sections = append(sections, heroSection)

	tags := data.TechStack()
	var tagPills []string
	for _, t := range tags {
		tagPills = append(tagPills, styles.Default.Badge.Render(" "+t+" "))
	}
	tagsStr := lipgloss.JoinHorizontal(lipgloss.Top, tagPills...)
	experienceSection := lipgloss.JoinVertical(lipgloss.Left,
		styles.Default.Section.Render("Experience (or the tech i have worked with)"),
		"",
		lipgloss.NewStyle().Width(contentWidth).Render(
			styles.Default.Muted.Render(
				"I've worked across frontend and backend stacks, created mobile and desktop apps, RAG systems, and developed some robotic systems. Below are technologies I use frequently:"),
		),
		"",
		tagsStr,
		"",
		styles.Default.Muted.Render("PS: Click any tag to view projects related to that technology."),
	)
	sections = append(sections, styles.Default.Box.Width(contentWidth).Render(experienceSection))

	uptoSection := lipgloss.JoinVertical(lipgloss.Left,
		styles.Default.Section.Render("What I am Upto These Days"),
		"",
		lipgloss.NewStyle().Width(contentWidth).Render(
			styles.Default.Body.Render(data.WhatImUpTo()),
		),
	)
	sections = append(sections, styles.Default.Box.Width(contentWidth).Render(uptoSection))

	// Section 4: Selected Projects (matches web featured projects section)
	projects := data.Projects()
	var featuredProjects []data.Project
	for _, p := range projects {
		if p.Featured {
			featuredProjects = append(featuredProjects, p)
		}
	}
	var projectCards []string
	for _, p := range featuredProjects {
		var badge string
		switch p.Status {
		case "active":
			badge = styles.Default.BadgeGreen.Render(" active ")
		case "archived":
			badge = styles.Default.BadgeYellow.Render(" archived ")
		default:
			badge = styles.Default.Badge.Render(" " + p.Status + " ")
		}
		starStr := ""
		if p.Featured {
			starStr = styles.Default.Selected.Render("★ ")
		}
		title := starStr + styles.Default.Title.Render(p.Name)
		desc := lipgloss.NewStyle().Width(contentWidth - 8).Render(
			lipgloss.NewStyle().MaxWidth(contentWidth - 8).Render(p.Description),
		)
		card := lipgloss.JoinVertical(lipgloss.Left,
			lipgloss.JoinHorizontal(lipgloss.Top, title, " ", styles.Default.Muted.Render(p.Year), " ", badge),
			desc,
		)
		projectCards = append(projectCards,
			styles.Default.Box.Width(contentWidth).Render(card),
		)
	}
	selectedProjectsSection := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Top,
			styles.Default.Section.Render("Selected Projects"),
			strings.Repeat(" ", contentWidth-len("Selected Projects")-len("View all →")),
			styles.Default.Selected.Render("View all →"),
		),
		"",
		lipgloss.JoinVertical(lipgloss.Left, projectCards...),
	)
	sections = append(sections, selectedProjectsSection)

	// Section 5: Featured Writing (matches web featured writing section)
	blogs := data.Blogs()
	var featuredBlogs []data.Blog
	for _, b := range blogs {
		if b.Featured {
			featuredBlogs = append(featuredBlogs, b)
		}
	}
	var blogCards []string
	for _, b := range featuredBlogs {
		starStr := ""
		if b.Featured {
			starStr = styles.Default.Selected.Render("★ ")
		}
		title := starStr + styles.Default.Title.Render(b.Title)
		desc := lipgloss.NewStyle().Width(contentWidth - 8).Render(
			lipgloss.NewStyle().MaxWidth(contentWidth - 8).Render(b.Description),
		)
		card := lipgloss.JoinVertical(lipgloss.Left,
			lipgloss.JoinHorizontal(lipgloss.Top, title, " ", styles.Default.Muted.Render(b.Date)),
			desc,
		)
		blogCards = append(blogCards,
			styles.Default.Box.Width(contentWidth).Render(card),
		)
	}
	featuredWritingSection := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.JoinHorizontal(lipgloss.Top,
			styles.Default.Section.Render("Featured Writing"),
			strings.Repeat(" ", contentWidth-len("Featured Writing")-len("View all →")),
			styles.Default.Selected.Render("View all →"),
		),
		"",
		lipgloss.JoinVertical(lipgloss.Left, blogCards...),
	)
	sections = append(sections, featuredWritingSection)

	// Stack all sections vertically
	layout := lipgloss.JoinVertical(lipgloss.Left,
		strings.Join(sections, "\n\n"),
	)
	return lipgloss.NewStyle().Width(width).Render(layout)
}

func About(bio string, social data.SocialMap, width int) string {
	contentWidth := clamp(width-8, 40, 100)

	bioBox := styles.Default.Box.Width(contentWidth).Render(
		lipgloss.JoinVertical(lipgloss.Left,
			styles.Default.Section.Render("Bio"),
			"",
			lipgloss.NewStyle().Width(contentWidth-4).Render(bio),
		),
	)

	var socialLines []string
	socialLines = append(socialLines, styles.Default.Section.Render("Connect"))
	socialLines = append(socialLines, "")
	label := map[string]string{
		"github":   "GitHub",
		"x":        "X/Twitter",
		"linkedin": "LinkedIn",
		"medium":   "Medium",
		"email":    "Email",
		"website":  "Website",
	}
	for k, v := range social {
		displayLabel := label[k]
		if displayLabel == "" {
			displayLabel = k
		}
		socialLines = append(socialLines, fmt.Sprintf("%-10s %s",
			styles.Default.Muted.Render(displayLabel),
			styles.Default.Link.Render(v),
		))
	}

	socialBox := styles.Default.Box.Width(contentWidth).Render(
		lipgloss.JoinVertical(lipgloss.Left, socialLines...),
	)

	layout := lipgloss.JoinVertical(lipgloss.Left, bioBox, "", socialBox)
	return lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(layout)
}

func Projects(projects []data.Project, cursor, width int, query string) data.ListResult {
	contentWidth := clamp(width-8, 40, 100)

	var filtered []data.Project
	q := strings.ToLower(query)
	for _, p := range projects {
		if query == "" {
			filtered = append(filtered, p)
			continue
		}
		
		match := strings.Contains(strings.ToLower(p.Name), q) ||
			strings.Contains(strings.ToLower(p.Description), q)
		for _, t := range p.Tags {
			if strings.Contains(strings.ToLower(t), q) {
				match = true
				break
			}
		}
		if match {
			filtered = append(filtered, p)
		}
	}

	var itemHeights []int
	var renderedItems []string
	prependedHeight := 0
	
	if query != "" {
		searchBar := styles.Default.Muted.Render("[ / ") + 
			styles.Default.Selected.Render(query) + 
			styles.Default.Muted.Render(" ]")
		bar := lipgloss.NewStyle().Width(contentWidth).Align(lipgloss.Center).Render(searchBar)
		renderedItems = append(renderedItems, bar, "")
		prependedHeight += lipgloss.Height(bar) + 1
	}

	if len(filtered) == 0 {
		msg := lipgloss.NewStyle().Width(contentWidth).Align(lipgloss.Center).Render(styles.Default.Muted.Render(fmt.Sprintf("No projects match '%s'", query)))
		renderedItems = append(renderedItems, msg)
		prependedHeight += lipgloss.Height(msg)
	}

	for i, p := range filtered {
		var badge string
		if p.Status == "active" {
			badge = styles.Default.BadgeGreen.Render(" " + p.Status + " ")
		} else if p.Status == "archived" {
			badge = styles.Default.BadgeYellow.Render(" " + p.Status + " ")
		} else {
			badge = styles.Default.Badge.Render(" " + p.Status + " ")
		}

		starStr := ""
		if p.Featured {
			starStr = styles.Default.Selected.Render("★ ")
		}

		title := p.Name
		if i == cursor {
			title = styles.Default.Selected.Render("▶ " + title)
		} else {
			title = "  " + title
		}

		desc := lipgloss.NewStyle().Width(contentWidth - 6).Render(styles.Default.Muted.Render(p.Description))

		tags := ""
		for _, t := range p.Tags {
			tags += styles.Default.Muted.Render("#"+t) + " "
		}

		line1 := lipgloss.JoinHorizontal(lipgloss.Top, starStr, title, " ", styles.Default.Muted.Render(p.Year), " ", badge)
		
		var renderedItem string
		if i == cursor {
			renderedItem = styles.Default.ActiveBox.Width(contentWidth).Render(
				lipgloss.JoinVertical(lipgloss.Left, line1, "", desc, "", tags),
			)
		} else {
			renderedItem = styles.Default.Box.Width(contentWidth).Render(
				lipgloss.JoinVertical(lipgloss.Left, line1, "", desc, "", tags),
			)
		}
		renderedItems = append(renderedItems, renderedItem)
		itemHeights = append(itemHeights, lipgloss.Height(renderedItem))
	}

	layout := lipgloss.JoinVertical(lipgloss.Left, renderedItems...)
	return data.ListResult{
		Content:         lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(layout),
		ItemHeights:     itemHeights,
		PrependedHeight: prependedHeight,
	}
}

func renderSection(title, content string, width int) string {
	if content == "" {
		return ""
	}
	md := renderMarkdown(content, width-2)
	return lipgloss.JoinVertical(lipgloss.Left,
		styles.Default.BorderLeft.Render(styles.Default.Section.Render(title)),
		"",
		lipgloss.NewStyle().Width(width-2).MarginLeft(2).Render(md),
		"",
	)
}

func ProjectDetail(p data.Project, width int) string {
	contentWidth := clamp(width-8, 40, 100)

	var badge string
	if p.Status == "active" {
		badge = styles.Default.BadgeGreen.Render(" " + p.Status + " ")
	} else if p.Status == "archived" {
		badge = styles.Default.BadgeYellow.Render(" " + p.Status + " ")
	} else {
		badge = styles.Default.Badge.Render(" " + p.Status + " ")
	}

	headerBox := styles.Default.Box.Width(contentWidth).Render(
		lipgloss.JoinHorizontal(lipgloss.Center,
			styles.Default.Title.Render(p.Name),
			"  ",
			styles.Default.Muted.Render(p.Year),
			"  ",
			badge,
		),
	)

	var techTags []string
	for _, t := range p.Tech {
		techTags = append(techTags, styles.Default.Badge.Render(" "+t+" "))
	}
	techStr := lipgloss.JoinHorizontal(lipgloss.Top, techTags...)

	var linkStrs []string
	for _, l := range p.Links {
		linkStrs = append(linkStrs, fmt.Sprintf("%s: %s", styles.Default.Muted.Render(l.Type), styles.Default.Link.Render(l.URL)))
	}
	linksStr := lipgloss.JoinVertical(lipgloss.Left, linkStrs...)

	metaBox := styles.Default.Box.Width(contentWidth).Render(
		lipgloss.JoinVertical(lipgloss.Left,
			styles.Default.Section.Render("Description"),
			"",
			lipgloss.NewStyle().Width(contentWidth-4).Render(p.Description),
			"",
			styles.Default.Section.Render("Technologies"),
			"",
			lipgloss.NewStyle().Width(contentWidth-4).Render(techStr),
			"",
			styles.Default.Section.Render("Links"),
			"",
			linksStr,
		),
	)

	detailsWidth := contentWidth
	if contentWidth >= 80 {
		detailsWidth = contentWidth/2 - 2
	}

	var sections []string
	if s := renderSection("Problem", p.ProblemStatement, detailsWidth); s != "" { sections = append(sections, s) }
	if s := renderSection("Solution", p.Solution, detailsWidth); s != "" { sections = append(sections, s) }
	if s := renderSection("Architecture", p.Architecture, detailsWidth); s != "" { sections = append(sections, s) }
	if s := renderSection("Problems Faced", p.ProblemsFaced, detailsWidth); s != "" { sections = append(sections, s) }
	if s := renderSection("Learnings", p.Learnings, detailsWidth); s != "" { sections = append(sections, s) }
	if s := renderSection("Future", p.FutureVision, detailsWidth); s != "" { sections = append(sections, s) }

	detailsStr := lipgloss.JoinVertical(lipgloss.Left, sections...)

	var layout string
	if contentWidth >= 80 {
		metaBox = styles.Default.Box.Width(contentWidth/2 - 2).Render(
			lipgloss.JoinVertical(lipgloss.Left,
				styles.Default.Section.Render("Description"),
				"",
				lipgloss.NewStyle().Width(contentWidth/2-6).Render(p.Description),
				"",
				styles.Default.Section.Render("Technologies"),
				"",
				lipgloss.NewStyle().Width(contentWidth/2-6).Render(techStr),
				"",
				styles.Default.Section.Render("Links"),
				"",
				linksStr,
			),
		)
		layout = lipgloss.JoinHorizontal(lipgloss.Top, metaBox, "    ", lipgloss.NewStyle().Width(contentWidth/2-2).Render(detailsStr))
	} else {
		layout = lipgloss.JoinVertical(lipgloss.Left, metaBox, "", detailsStr)
	}

	fullContent := lipgloss.JoinVertical(lipgloss.Left, headerBox, "", layout)
	return styles.Default.App.Width(width).Render(fullContent)
}

func Skills(skills []data.Skill, width int) string {
	contentWidth := clamp(width-8, 40, 100)

	cats := make(map[string][]data.Skill)
	for _, s := range skills {
		cats[s.Category] = append(cats[s.Category], s)
	}

	var sections []string
	for cat, catSkills := range cats {
		var skillLines []string
		for _, s := range catSkills {
			filled := s.Level / 10
			empty := 10 - filled
			bar := styles.Default.SkillBarFilled.Render(strings.Repeat("█", filled)) +
				styles.Default.SkillBarEmpty.Render(strings.Repeat("▒", empty))
			
			line := fmt.Sprintf("%-20s %s %3d%%", s.Name, bar, s.Level)
			skillLines = append(skillLines, line)
		}
		
		box := styles.Default.Box.Width(contentWidth).Render(
			lipgloss.JoinVertical(lipgloss.Left,
				styles.Default.Section.Render(cat),
				"",
				lipgloss.JoinVertical(lipgloss.Left, skillLines...),
			),
		)
		sections = append(sections, box)
	}

	layout := lipgloss.JoinVertical(lipgloss.Left, sections...)
	return lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(layout)
}

func Blogs(blogs []data.Blog, cursor, width int, query string) data.ListResult {
	contentWidth := clamp(width-8, 40, 100)

	var filtered []data.Blog
	q := strings.ToLower(query)
	for _, b := range blogs {
		if query == "" {
			filtered = append(filtered, b)
			continue
		}
		
		match := strings.Contains(strings.ToLower(b.Title), q) ||
			strings.Contains(strings.ToLower(b.Description), q)
		for _, t := range b.Tags {
			if strings.Contains(strings.ToLower(t), q) {
				match = true
				break
			}
		}
		if match {
			filtered = append(filtered, b)
		}
	}

	var itemHeights []int
	var renderedItems []string
	prependedHeight := 0

	if query != "" {
		searchBar := styles.Default.Muted.Render("[ / ") + 
			styles.Default.Selected.Render(query) + 
			styles.Default.Muted.Render(" ]")
		bar := lipgloss.NewStyle().Width(contentWidth).Align(lipgloss.Center).Render(searchBar)
		renderedItems = append(renderedItems, bar, "")
		prependedHeight += lipgloss.Height(bar) + 1
	}

	if len(filtered) == 0 {
		msg := lipgloss.NewStyle().Width(contentWidth).Align(lipgloss.Center).Render(styles.Default.Muted.Render(fmt.Sprintf("No blogs match '%s'", query)))
		renderedItems = append(renderedItems, msg)
		prependedHeight += lipgloss.Height(msg)
	}

	for i, b := range filtered {
		starStr := ""
		if b.Featured {
			starStr = styles.Default.Selected.Render("★ ")
		}

		title := b.Title
		if i == cursor {
			title = styles.Default.Selected.Render("▶ " + title)
		} else {
			title = "  " + title
		}

		desc := lipgloss.NewStyle().Width(contentWidth - 6).Render(styles.Default.Muted.Render(b.Description))

		tags := ""
		for _, t := range b.Tags {
			tags += styles.Default.Muted.Render("#"+t) + " "
		}

		line1 := lipgloss.JoinHorizontal(lipgloss.Top, starStr, title, " ", styles.Default.Muted.Render(b.Date))
		
		var renderedItem string
		if i == cursor {
			renderedItem = styles.Default.ActiveBox.Width(contentWidth).Render(
				lipgloss.JoinVertical(lipgloss.Left, line1, "", desc, "", tags),
			)
		} else {
			renderedItem = styles.Default.Box.Width(contentWidth).Render(
				lipgloss.JoinVertical(lipgloss.Left, line1, "", desc, "", tags),
			)
		}
		renderedItems = append(renderedItems, renderedItem)
		itemHeights = append(itemHeights, lipgloss.Height(renderedItem))
	}

	layout := lipgloss.JoinVertical(lipgloss.Left, renderedItems...)
	return data.ListResult{
		Content:         lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(layout),
		ItemHeights:     itemHeights,
		PrependedHeight: prependedHeight,
	}
}

func BlogDetail(b data.Blog, width int) string {
	contentWidth := clamp(width-8, 40, 100)

	tags := ""
	for _, t := range b.Tags {
		tags += styles.Default.Badge.Render(" "+t+" ") + " "
	}

	headerBox := styles.Default.Box.Width(contentWidth).Render(
		lipgloss.JoinVertical(lipgloss.Left,
			styles.Default.Title.Render(b.Title),
			"",
			lipgloss.JoinHorizontal(lipgloss.Top, styles.Default.Muted.Render(b.Date), "  ", tags),
		),
	)

	bodyBox := styles.Default.Box.Width(contentWidth).Render(
		renderMarkdown(b.Content, contentWidth-4),
	)

	var linkStrs []string
	if len(b.Links) > 0 {
		linkStrs = append(linkStrs, styles.Default.Section.Render("Links"), "")
		for _, l := range b.Links {
			linkStrs = append(linkStrs, fmt.Sprintf("%s: %s", styles.Default.Muted.Render(l.Type), styles.Default.Link.Render(l.URL)))
		}
	}
	linksBox := ""
	if len(linkStrs) > 0 {
		linksBox = styles.Default.Box.Width(contentWidth).Render(
			lipgloss.JoinVertical(lipgloss.Left, linkStrs...),
		)
	}

	fullContent := lipgloss.JoinVertical(lipgloss.Left, headerBox, "", bodyBox)
	if linksBox != "" {
		fullContent = lipgloss.JoinVertical(lipgloss.Left, fullContent, "", linksBox)
	}

	return styles.Default.App.Width(width).Render(fullContent)
}

func ContactForm(formView string, width int) string {
	contentWidth := clamp(width-8, 40, 100)
	
	box := styles.Default.Box.Width(contentWidth).Render(
		lipgloss.JoinVertical(lipgloss.Left,
			styles.Default.Section.Render("Send a Message"),
			"",
			formView,
		),
	)
	
	return lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(box)
}

func ContactDone(c data.Contact, width int) string {
	contentWidth := clamp(width-8, 40, 100)
	
	box := styles.Default.Box.Width(contentWidth).Render(
		lipgloss.JoinVertical(lipgloss.Left,
			styles.Default.BadgeGreen.Render(" Message Sent "),
			"",
			fmt.Sprintf("Thanks for reaching out, %s!", c.Name),
			"I will get back to you at " + styles.Default.Link.Render(c.Email) + " soon.",
		),
	)
	
	return lipgloss.NewStyle().Width(width).Align(lipgloss.Center).Render(box)
}

func HelpOverlay(screen data.Screen, width, height int) string {
	contentWidth := clamp(width-20, 30, 80)
	var keys []string

	formatKey := func(key, desc string) string {
		return fmt.Sprintf("  %-15s %s", styles.Default.Selected.Render(key), styles.Default.Muted.Render(desc))
	}

	switch screen {
	case data.ScreenHome:
		keys = []string{
			formatKey("↑↓", "Select section"),
			formatKey("→ / enter", "Go to section"),
			formatKey("←", "(already at home)"),
			formatKey("?", "Toggle this help"),
			formatKey("q", "Quit"),
		}
	case data.ScreenProjects:
		keys = []string{
			formatKey("↑↓", "Navigate projects"),
			formatKey("→ / enter", "View project detail"),
			formatKey("←", "Back to home"),
			formatKey("/", "Search projects"),
			formatKey("?", "Toggle help"),
			formatKey("q", "Quit"),
		}
	case data.ScreenProjectDetail, data.ScreenBlogDetail:
		kind := "projects"
		if screen == data.ScreenBlogDetail {
			kind = "blogs"
		}
		keys = []string{
			formatKey("↑↓", "Scroll content"),
			formatKey("←", "Back to "+kind),
			formatKey("g", "Jump to top"),
			formatKey("G", "Jump to bottom"),
			formatKey("?", "Toggle help"),
			formatKey("q", "Quit"),
		}
	case data.ScreenBlogs:
		keys = []string{
			formatKey("↑↓", "Navigate blogs"),
			formatKey("→ / enter", "Read article"),
			formatKey("←", "Back to home"),
			formatKey("/", "Search blogs"),
			formatKey("?", "Toggle help"),
			formatKey("q", "Quit"),
		}
	case data.ScreenAbout, data.ScreenSkills:
		keys = []string{
			formatKey("←", "Back"),
			formatKey("→", "Forward"),
			formatKey("?", "Toggle help"),
			formatKey("q", "Quit"),
		}
	}

	title := styles.Default.Title.Render(" Help ")
	content := lipgloss.JoinVertical(lipgloss.Left, title, "", lipgloss.JoinVertical(lipgloss.Left, keys...))

	box := styles.Default.Box.Width(contentWidth).Render(content)

	return lipgloss.NewStyle().Width(width).Height(height).Align(lipgloss.Center, lipgloss.Center).Render(box)
}

