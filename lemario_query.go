package rae

import (
	"net/url"
	"strconv"
)

// LemarioQuery selects lemmas of the dictionary. Zero fields do not filter.
type LemarioQuery struct {
	// Pattern selects lemmas by shape: "_" or "?" stand for one character and
	// "*" for any run of characters ("c_s_", "*ción"). It ignores tildes.
	Pattern string
	// Length is the number of letters, leaving out spaces and hyphens.
	Length     int
	Difficulty Difficulty
	// Limit and Offset bound the page of Client.Lemario; Client.LemarioRandom
	// ignores them.
	Limit  int
	Offset int
}

func (q LemarioQuery) values() url.Values {
	values := url.Values{}
	if q.Pattern != "" {
		values.Set("pattern", q.Pattern)
	}
	if q.Length > 0 {
		values.Set("length", strconv.Itoa(q.Length))
	}
	if q.Difficulty != "" {
		values.Set("difficulty", string(q.Difficulty))
	}
	if q.Limit > 0 {
		values.Set("limit", strconv.Itoa(q.Limit))
	}
	if q.Offset > 0 {
		values.Set("offset", strconv.Itoa(q.Offset))
	}
	return values
}
