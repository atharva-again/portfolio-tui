package data

type Screen int

const (
	ScreenHome Screen = iota
	ScreenAbout
	ScreenProjects
	ScreenProjectDetail
	ScreenSkills
	ScreenBlogs
	ScreenBlogDetail
	ScreenContact
)

type ListResult struct {
	Content          string
	ItemHeights      []int
	PrependedHeight  int
}

