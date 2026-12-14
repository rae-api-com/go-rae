package rae

// Existence answers whether the dictionary has a word. Inflected forms
// ("gatos", "fusionamos") exist and are not lemmas.
type Existence struct {
	Query  string `json:"query"`
	Exists bool   `json:"exists"`
	// Word is the official spelling: "arbol" exists as "árbol".
	Word  string `json:"word,omitempty"`
	Lemma bool   `json:"lemma"`
}
