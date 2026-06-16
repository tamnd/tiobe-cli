package tiobe

// Entry is one row from the TIOBE programming language index.
type Entry struct {
	Rank     int    `json:"rank"      csv:"rank"      tsv:"rank"`
	PrevRank string `json:"prev_rank" csv:"prev_rank" tsv:"prev_rank"`
	Language string `json:"language"  csv:"language"  tsv:"language"`
	Rating   string `json:"rating"    csv:"rating"    tsv:"rating"`
	Change   string `json:"change"    csv:"change"    tsv:"change"`
}

// Info holds aggregate statistics for the TIOBE index.
type Info struct {
	TotalLanguages int    `json:"total_languages"`
	TopLanguage    string `json:"top_language"`
	SiteURL        string `json:"site_url"`
	IndexURL       string `json:"index_url"`
}
