package domain

type SearchItem struct {
	DirPath      string
	RelativePath string
	Content      string
	Summary      string
}

type Match struct {
	Item           SearchItem
	PathMatches    [][2]int
	SummaryMatches [][2]int
	Rank           int
}
