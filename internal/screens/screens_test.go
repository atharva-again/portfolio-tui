package screens

import (
	"testing"

	"github.com/verma/portfolio-cli/internal/data"
)

func TestHeader(t *testing.T) {
	tests := []struct {
		name   string
		screen data.Screen
	}{
		{"home", data.ScreenHome},
		{"about", data.ScreenAbout},
		{"projects", data.ScreenProjects},
		{"project_detail", data.ScreenProjectDetail},
		{"skills", data.ScreenSkills},
		{"blogs", data.ScreenBlogs},
		{"blog_detail", data.ScreenBlogDetail},
		{"contact", data.ScreenContact},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := Header(tc.screen, 80, nil)
			if result == "" {
				t.Errorf("Header(%v) returned empty string", tc.screen)
			}
		})
	}
}

func TestFooter(t *testing.T) {
	tests := []struct {
		name   string
		screen data.Screen
	}{
		{"home", data.ScreenHome},
		{"about", data.ScreenAbout},
		{"projects", data.ScreenProjects},
		{"project_detail", data.ScreenProjectDetail},
		{"skills", data.ScreenSkills},
		{"blogs", data.ScreenBlogs},
		{"blog_detail", data.ScreenBlogDetail},
		{"contact", data.ScreenContact},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := Footer(tc.screen, 80, "")
			if result == "" {
				t.Errorf("Footer(%v) returned empty string", tc.screen)
			}
		})
	}
}

func TestHome(t *testing.T) {
	result := Home(80, 24, 0)
	if result == "" {
		t.Error("Home(80, 24, 0) returned empty string")
	}
}

func TestProjects(t *testing.T) {
	projects := []data.Project{
		{Name: "Test Project", Description: "A test project", Tech: []string{"Go"}, Stars: 10},
		{Name: "Another Project", Description: "Another test", Tech: []string{"Go", "Python"}, Stars: 1},
	}
	result := Projects(projects, 0, 80, "")
	if result.Content == "" {
		t.Error("Projects() returned empty content")
	}
}

func TestBlogs(t *testing.T) {
	blogs := []data.Blog{
		{Title: "Test Blog", Description: "A test blog", Date: "2024-01-01"},
	}
	result := Blogs(blogs, 0, 80, "")
	if result.Content == "" {
		t.Error("Blogs() returned empty content")
	}
}

func TestProjectsFilter(t *testing.T) {
	projects := []data.Project{
		{Name: "Test Project", Description: "A test project", Tech: []string{"Go"}, Stars: 10},
	}
	result := Projects(projects, 0, 80, "Nonexistent")
	if result.Content == "" {
		t.Error("Projects() with filter returned empty content")
	}
}

func TestSkills(t *testing.T) {
	skills := []data.Skill{
		{Name: "Go", Level: 4, Category: "Backend"},
		{Name: "TypeScript", Level: 3, Category: "Frontend"},
	}

	t.Run("with_skills", func(t *testing.T) {
		result := Skills(skills, 80)
		if result == "" {
			t.Error("Skills with data returned empty string")
		}
	})

	t.Run("empty_skills", func(t *testing.T) {
		Skills(nil, 80)
	})
}

func TestContactForm(t *testing.T) {
	result := ContactForm("> name: ", 80)
	if result == "" {
		t.Error("ContactForm returned empty string")
	}
}

func TestContactDone(t *testing.T) {
	contact := data.Contact{
		Name:    "Test User",
		Email:   "test@example.com",
		Message: "Hello, this is a test message",
	}

	result := ContactDone(contact, 80)
	if result == "" {
		t.Error("ContactDone returned empty string")
	}
}
