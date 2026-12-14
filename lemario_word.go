package rae

// LemarioWord is a lemma as the lemario lists it. Difficulty is empty when
// the usage frequency of the word is unknown.
type LemarioWord struct {
	Word       string     `json:"word"`
	Difficulty Difficulty `json:"difficulty,omitempty"`
}
