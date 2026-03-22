package data

import (
	_ "embed"
	"encoding/json"
	"errors"
	"log/slog"
)

//go:embed portfolio.json
var portfolioJSON []byte

type PortfolioData struct {
	Version     string    `json:"version"`
	Name        string    `json:"name"`
	Tagline     string    `json:"tagline"`
	Ascii       string    `json:"ascii"`
	Projects    []Project `json:"projects"`
	Blogs       []Blog    `json:"blogs"`
	Skills      []Skill   `json:"skills"`
	Bio         string    `json:"bio"`
	Social      SocialMap `json:"social"`
	TechStack   []string  `json:"techStack"`
	WhatImUpTo  string    `json:"whatImUpTo"`
}

type SocialMap map[string]string

type Project struct {
	ID               string        `json:"id"`
	Name             string        `json:"name"`
	Description      string        `json:"description"`
	Year             string        `json:"year"`
	Links            []ProjectLink `json:"links"`
	Tech             []string      `json:"tech"`
	Tags             []string      `json:"tags"`
	Status           string        `json:"status"`
	Featured         bool          `json:"featured"`
	Stars            int           `json:"stars"`
	ProblemStatement string        `json:"problemStatement"`
	Solution         string        `json:"solution"`
	Architecture     string        `json:"architecture"`
	ProblemsFaced    string        `json:"problemsFaced"`
	Learnings        string        `json:"learnings"`
	FutureVision     string        `json:"futureVision"`
}

type ProjectLink struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type Blog struct {
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Date        string     `json:"date"`
	Tags        []string   `json:"tags"`
	Links       []BlogLink `json:"links"`
	Featured    bool       `json:"featured"`
	Content     string     `json:"content"`
}

type BlogLink struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type Skill struct {
	Name     string `json:"name"`
	Level    int    `json:"level"`
	Category string `json:"category"`
}

type Contact struct {
	Name    string `json:"name,omitempty"`
	Email   string `json:"email,omitempty"`
	Message string `json:"message,omitempty"`
}

var (
	Portfolio       PortfolioData
	ErrEmptyPortfolio = errors.New("portfolio data is empty")
	ErrInvalidJSON    = errors.New("portfolio data is not valid JSON")
)

func init() {
	if err := LoadPortfolio(); err != nil {
		slog.Error("failed to load portfolio data", "error", err)
	}
}

func LoadPortfolio() error {
	if len(portfolioJSON) == 0 {
		return ErrEmptyPortfolio
	}
	var data PortfolioData
	if err := json.Unmarshal(portfolioJSON, &data); err != nil {
		return errors.Join(ErrInvalidJSON, err)
	}
	Portfolio = data
	slog.Debug("portfolio data loaded",
		"version", Portfolio.Version,
		"projects", len(Portfolio.Projects),
		"blogs", len(Portfolio.Blogs),
		"skills", len(Portfolio.Skills),
	)
	return nil
}

func Projects() []Project { return Portfolio.Projects }
func Blogs() []Blog          { return Portfolio.Blogs }
func Skills() []Skill       { return Portfolio.Skills }
func Bio() string            { return Portfolio.Bio }
func Social() SocialMap      { return Portfolio.Social }
func Name() string            { return Portfolio.Name }
func Tagline() string         { return Portfolio.Tagline }
func Ascii() string           { return Portfolio.Ascii }
func TechStack() []string     { return Portfolio.TechStack }
func WhatImUpTo() string      { return Portfolio.WhatImUpTo }

func ProjectByID(id string) *Project {
	for i := range Portfolio.Projects {
		if Portfolio.Projects[i].ID == id {
			return &Portfolio.Projects[i]
		}
	}
	return nil
}

func BlogBySlug(slug string) *Blog {
	for i := range Portfolio.Blogs {
		if Portfolio.Blogs[i].Slug == slug {
			return &Portfolio.Blogs[i]
		}
	}
	return nil
}
