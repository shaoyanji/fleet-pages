package main

import "fmt"

// Trigram is one row of the canonical Bagua table.
type Trigram struct {
	Glyph   string
	Name    string
	Bits    string
	Code    int
	Meaning string
	Act     string
}

// Trigrams is the canonical table (code = epistemics + 2*ontology + 4*policy).
var Trigrams = []Trigram{
	{"☰", "qian", "111", 7, "full-triad-oracle", "synthesize"},
	{"☱", "dui", "110", 6, "structural-policy", "validate"},
	{"☲", "li", "101", 5, "evidenced-policy", "ground"},
	{"☳", "zhen", "100", 4, "policy-boundary", "act"},
	{"☴", "xun", "011", 3, "typed-claim", "tension"},
	{"☵", "kan", "010", 2, "ontology-only", "uncertainty"},
	{"☶", "gen", "001", 1, "epistemic-only", "halt"},
	{"☷", "kun", "000", 0, "ungrounded-prose", "eof"},
}

// precedence is the fan-in order: defensive beats forward.
var precedence = []string{"gen", "xun", "kan", "dui", "zhen", "li", "qian", "kun"}

// Lookup returns the trigram with the given name.
func Lookup(name string) (Trigram, bool) {
	for _, t := range Trigrams {
		if t.Name == name {
			return t, true
		}
	}
	return Trigram{}, false
}

// Bagua is the JSON form of an annotation, stored under the key "bagua".
type Bagua struct {
	V            int    `json:"v"`
	Trigram      string `json:"trigram"`
	Bits         string `json:"bits"`
	Code         int    `json:"code"`
	Meaning      string `json:"meaning"`
	Act          string `json:"act"`
	EvidenceTier string `json:"evidence_tier"`
	EvidenceRank int    `json:"evidence_rank"`
	ParetoParity bool   `json:"pareto_parity"`
	Holds        bool   `json:"holds"`
	Byte         int    `json:"byte"`
}

// OracleByte computes code + evidence_rank*8 + parity*64 + holds*128.
func OracleByte(code, rank int, parity, holds bool) int {
	b := code + rank*8
	if parity {
		b += 64
	}
	if holds {
		b += 128
	}
	return b
}

// NewBagua builds an annotation for a trigram name. Unknown names yield kun.
func NewBagua(name string, tier string, rank int, parity, holds bool) Bagua {
	t, ok := Lookup(name)
	if !ok {
		t, _ = Lookup("kun")
	}
	return Bagua{
		V: 1, Trigram: t.Name, Bits: t.Bits, Code: t.Code, Meaning: t.Meaning, Act: t.Act,
		EvidenceTier: tier, EvidenceRank: rank, ParetoParity: parity, Holds: holds,
		Byte: OracleByte(t.Code, rank, parity, holds),
	}
}

// Tag renders the canonical greppable tag.
func (b Bagua) Tag() string {
	return fmt.Sprintf("[bagua:%s:%s:%d:%s:%s]", b.Trigram, b.Bits, b.Code, b.Meaning, b.Act)
}

// Glyph returns the trigram glyph, or "" if unknown.
func (b Bagua) Glyph() string {
	t, _ := Lookup(b.Trigram)
	return t.Glyph
}

// FanIn returns the winning trigram name among names by fan-in precedence.
// An empty input yields "kun".
func FanIn(names ...string) string {
	best := len(precedence)
	for _, n := range names {
		for i, p := range precedence {
			if p == n && i < best {
				best = i
			}
		}
	}
	if best == len(precedence) {
		return "kun"
	}
	return precedence[best]
}
