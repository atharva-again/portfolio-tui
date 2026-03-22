package data

import (
	"os"
	"testing"
)

func TestLoadPortfolio_Success(t *testing.T) {
	data := `{"version":"1.0.0","projects":[],"blogs":[],"skills":[],"bio":"test","social":{}}`
	original := portfolioJSON
	portfolioJSON = []byte(data)
	defer func() { portfolioJSON = original }()

	Portfolio = PortfolioData{}
	err := LoadPortfolio()
	if err != nil {
		t.Errorf("LoadPortfolio() unexpected error: %v", err)
	}
	if Portfolio.Version != "1.0.0" {
		t.Errorf("expected version 1.0.0, got %s", Portfolio.Version)
	}
}

func TestLoadPortfolio_EmptyJSON(t *testing.T) {
	original := portfolioJSON
	portfolioJSON = []byte("")
	defer func() { portfolioJSON = original }()

	Portfolio = PortfolioData{}
	err := LoadPortfolio()
	if err != ErrEmptyPortfolio {
		t.Errorf("expected ErrEmptyPortfolio, got %v", err)
	}
}

func TestLoadPortfolio_InvalidJSON(t *testing.T) {
	original := portfolioJSON
	portfolioJSON = []byte("{invalid json}")
	defer func() { portfolioJSON = original }()

	Portfolio = PortfolioData{}
	err := LoadPortfolio()
	if err == nil {
		t.Error("expected error for invalid JSON, got nil")
	}
}

func TestProjectByID(t *testing.T) {
	data := `{"version":"1.0.0","projects":[{"id":"test","name":"Test","description":"desc","year":"","links":[],"tech":[],"tags":[],"status":"","featured":false,"stars":0,"problemStatement":"","solution":"","architecture":"","problemsFaced":"","learnings":"","futureVision":""}],"blogs":[],"skills":[],"bio":"","social":{}}`
	original := portfolioJSON
	portfolioJSON = []byte(data)
	Portfolio = PortfolioData{}
	LoadPortfolio()
	portfolioJSON = original

	t.Run("found", func(t *testing.T) {
		p := ProjectByID("test")
		if p == nil {
			t.Fatal("expected project, got nil")
		}
		if p.Name != "Test" {
			t.Errorf("expected name Test, got %s", p.Name)
		}
	})

	t.Run("not_found", func(t *testing.T) {
		p := ProjectByID("nonexistent")
		if p != nil {
			t.Errorf("expected nil for nonexistent project, got %v", p)
		}
	})
}

func TestProjects_HasData(t *testing.T) {
	if len(Projects()) == 0 && len(Portfolio.Projects) == 0 {
		t.Skip("no projects loaded (may be expected in test environment)")
	}

	if len(Projects()) != len(Portfolio.Projects) {
		t.Errorf("Projects() length mismatch: got %d, want %d", len(Projects()), len(Portfolio.Projects))
	}
}

func TestSkills_HasData(t *testing.T) {
	if len(Skills()) == 0 && len(Portfolio.Skills) == 0 {
		t.Skip("no skills loaded (may be expected in test environment)")
	}

	if len(Skills()) != len(Portfolio.Skills) {
		t.Errorf("Skills() length mismatch: got %d, want %d", len(Skills()), len(Portfolio.Skills))
	}
}

func TestSocial(t *testing.T) {
	if len(Social()) == 0 && len(Portfolio.Social) == 0 {
		t.Skip("no social links loaded")
	}
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
