package data

import "strings"

type ProjectItem struct {
	Project Project
}

func (p ProjectItem) FilterValue() string {
	return p.Project.Name + " " + p.Project.Description + " " + strings.Join(p.Project.Tags, " ")
}

type BlogItem struct {
	Blog Blog
}

func (b BlogItem) FilterValue() string {
	return b.Blog.Title + " " + b.Blog.Description + " " + strings.Join(b.Blog.Tags, " ")
}
