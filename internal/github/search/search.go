package search

type Page struct {
	Items []Result
}

type Result struct {
	Path string
	Repository Repo
}

type Repo struct {
	Full_Name string
}
