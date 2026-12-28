package gomorphy

import "strings"

// Form is a word form with its OpenCorpora tag ("NOUN,anim,masc plur,loct").
type Form struct {
	Word string
	Tag  string
}

// Parse is one parse of a word form: its tag and the whole lexeme
// (every form of the paradigm, the normal form first).
type Parse struct {
	Tag    string
	Lexeme []Form
}

// Parses returns every parse of word, lowercased; "ё" is significant (no
// "е"/"ё" substitution). It returns nil if the word is not in the dictionary.
func (a *Analyzer) Parses(word string) []Parse {
	lower := strings.ToLower(strings.TrimSpace(word))
	if lower == "" {
		return nil
	}
	var out []Parse
	for _, e := range a.words.get(lower) {
		para := a.paradigms[e.paradigmID]
		n := len(para) / 3
		if int(e.formIdx) >= n {
			continue
		}
		stem, ok := a.extractStem(lower, para, n, int(e.formIdx))
		if !ok {
			continue
		}
		p := Parse{Tag: a.tagAt(para, n, int(e.formIdx))}
		for i := 0; i < n; i++ {
			p.Lexeme = append(p.Lexeme, Form{
				Word: paradigmPrefixes[para[2*n+i]] + stem + a.suffixes[para[i]],
				Tag:  a.tagAt(para, n, i),
			})
		}
		out = append(out, p)
	}
	return out
}

// tagAt returns the tag of the i-th form of a paradigm with n forms.
func (a *Analyzer) tagAt(para []uint16, n, i int) string {
	id := int(para[n+i])
	if id >= len(a.gramtab) {
		return ""
	}
	return a.gramtab[id]
}
