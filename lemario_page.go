package rae

// LemarioPage is one page of a lemario search, with the total it was cut from.
type LemarioPage struct {
	Words  []LemarioWord `json:"words"`
	Total  int64         `json:"total"`
	Limit  int           `json:"limit"`
	Offset int           `json:"offset"`
}
