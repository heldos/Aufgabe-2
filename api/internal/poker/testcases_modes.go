package poker

import (
	"fmt"
	"sort"
	"strings"
)

func cardsStr(cs []Card) string {
	return strings.Join(CardsToStrings(cs), " ")
}

func sortCardsDesc(cs []Card) []Card {
	out := append([]Card{}, cs...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].R != out[j].R {
			return out[i].R > out[j].R
		}
		return out[i].S > out[j].S
	})
	return out
}

// --------------------
// MODE 1: nur Hand-Typ bestimmen
// --------------------

type Mode1Case struct {
	ExpectedCategory string
	Hand             []string // genau 5 Karten
}

func Mode1HTTP() (string, error) {
	var out string
	out += "=== MODE 1: hand type bestimmen ===\n"

cases := []Mode1Case{
	// --- Straight Flush / Royal Flush ---
	{ExpectedCategory: "straight_flush", Hand: []string{"SA", "SK", "SQ", "SJ", "ST"}}, // (eigentlich Royal Flush, falls du es getrennt hast: "royal_flush")
	{ExpectedCategory: "straight_flush", Hand: []string{"H3", "H4", "H5", "H6", "H7"}},
	{ExpectedCategory: "straight_flush", Hand: []string{"S7", "S8", "S9", "ST", "SJ"}},

	// Optional: wenn du Royal Flush als eigene Kategorie hast
	{ExpectedCategory: "royal_flush", Hand: []string{"DT", "DJ", "DQ", "DK", "DA"}},

	// --- Four of a Kind ---
	{ExpectedCategory: "four_of_a_kind", Hand: []string{"CA", "DA", "HA", "SA", "D2"}},
	{ExpectedCategory: "four_of_a_kind", Hand: []string{"S5", "D5", "C5", "H5", "HA"}},
	{ExpectedCategory: "four_of_a_kind", Hand: []string{"HT", "ST", "CT", "DT", "HK"}},

	// --- Full House ---
	{ExpectedCategory: "full_house", Hand: []string{"CK", "DK", "HK", "C9", "D9"}},
	{ExpectedCategory: "full_house", Hand: []string{"HQ", "SQ", "CQ", "DT", "HT"}}, // QQQTT
	{ExpectedCategory: "full_house", Hand: []string{"SA", "HA", "DA", "C8", "D8"}}, // AA A 88

	// --- Flush (kein Straight Flush) ---
	{ExpectedCategory: "flush", Hand: []string{"HA", "H9", "H7", "H4", "H2"}},
	{ExpectedCategory: "flush", Hand: []string{"D3", "D6", "DT", "DJ", "DK"}}, // sicher kein Straight
	{ExpectedCategory: "flush", Hand: []string{"C2", "C6", "C9", "CJ", "CK"}},

	// --- Straight (inkl. Wheel A-2-3-4-5) ---
	{ExpectedCategory: "straight", Hand: []string{"S9", "D8", "H7", "C6", "S5"}},
	{ExpectedCategory: "straight", Hand: []string{"H3", "S4", "C5", "S6", "HT"}},
	{ExpectedCategory: "straight", Hand: []string{"SA", "D2", "H3", "C4", "S5"}}, // Wheel: A2345
	{ExpectedCategory: "straight", Hand: []string{"DT", "S9", "H8", "C7", "D6"}}, // T-9-8-7-6

	// --- Three of a Kind ---
	{ExpectedCategory: "three_of_a_kind", Hand: []string{"C7", "D7", "H7", "SA", "D2"}},
	{ExpectedCategory: "three_of_a_kind", Hand: []string{"HA", "SA", "DA", "H3", "HT"}}, //   AAA + Kicker
	{ExpectedCategory: "three_of_a_kind", Hand: []string{"CQ", "DQ", "HQ", "S4", "D2"}},

	// --- Two Pair ---
	{ExpectedCategory: "two_pair", Hand: []string{"CQ", "DQ", "H9", "S9", "D3"}},
	{ExpectedCategory: "two_pair", Hand: []string{"SA", "DA", "CK", "HK", "D6"}}, // AA + KK
	{ExpectedCategory: "two_pair", Hand: []string{"SJ", "DJ", "C5", "H5", "C2"}}, // JJ + 55

	// --- One Pair ---
	{ExpectedCategory: "one_pair", Hand: []string{"CT", "DT", "HA", "S7", "D2"}},
	{ExpectedCategory: "one_pair", Hand: []string{"SK", "HK", "C8", "C7", "D2"}},
	{ExpectedCategory: "one_pair", Hand: []string{"H6", "D6", "SA", "DK", "C2"}},

	// --- High Card (kein Pair/kein Straight/kein Flush) ---
	{ExpectedCategory: "high_card", Hand: []string{"SA", "D9", "H7", "C4", "D2"}},
	{ExpectedCategory: "high_card", Hand: []string{"D6", "S9", "H4", "S3", "C2"}},
	{ExpectedCategory: "high_card", Hand: []string{"DK", "S9", "H7", "C4", "D2"}},
}

	for i, tc := range cases {
		cs, err := ParseCards(tc.Hand)
		if err != nil {
			return "", fmt.Errorf("mode1 #%d parse: %w", i+1, err)
		}
		cs = sortCardsDesc(cs)
		v := eval5(cs)

		out += fmt.Sprintf("#%02d hand=%s => got=%s expected=%s\n",
			i+1, cardsStr(cs), v.Category.String(), tc.ExpectedCategory)
	}

	return out, nil
}

// --------------------
// MODE 2: zwei Hände vergleichen + RESULT ausgeben
// RESULT: PLAYER 1 / PLAYER 2 / TIE
// --------------------

type Mode2Case struct {
	Hand1 []string // 5 Karten
	Hand2 []string // 5 Karten
}

func Mode2HTTP() (string, error) {
	var out string
	out += "=== MODE 2: gewinner bestimmen ===\n"

	cases := []Mode2Case{
	{Hand1: []string{"CA", "SK", "S9", "D6", "H4"}, Hand2: []string{"HA", "SQ", "S9", "D6", "H4"}},
	{Hand1: []string{"DQ", "S9", "C7", "D6", "H4"}, Hand2: []string{"DJ", "S9", "C8", "D6", "H4"}},

	{Hand1: []string{"DK", "SK", "HT", "C8", "C7"}, Hand2: []string{"H8", "C8", "SK", "HT", "C7"}},
	{Hand1: []string{"DK", "HT", "C8", "C7", "SK"}, Hand2: []string{"HT", "H8", "SK", "C7", "C8"}},

	{Hand1: []string{"DK", "SK", "HT", "C8", "C7"}, Hand2: []string{"HK", "SK", "HT", "C8", "C7"}},
	{Hand1: []string{"C8", "DK", "SK", "HT", "C7"}, Hand2: []string{"HK", "C8", "C7", "SK", "HT"}},

	{Hand1: []string{"HA", "DA", "ST", "C9", "C6"}, Hand2: []string{"HA", "DA", "ST", "C9", "H7"}},
	{Hand1: []string{"C6", "C9", "ST", "DA", "HA"}, Hand2: []string{"HA", "DA", "C9", "ST", "H7"}},

	{Hand1: []string{"HA", "SA", "D6", "H6", "CK"}, Hand2: []string{"CQ", "DQ", "D6", "H6", "SA"}},
	{Hand1: []string{"HQ", "DQ", "D6", "H6", "SA"}, Hand2: []string{"SQ", "DQ", "D6", "H6", "SA"}},
	{Hand1: []string{"HQ", "DQ", "C6", "D6", "SA"}, Hand2: []string{"CA", "SA", "HK", "CK", "DQ"}},

	{Hand1: []string{"HJ", "SJ", "CJ", "SA", "C8"}, Hand2: []string{"D3", "H3", "C3", "SA", "SJ"}},
	{Hand1: []string{"D3", "H3", "C3", "SA", "SJ"}, Hand2: []string{"D3", "H3", "S3", "SA", "SJ"}},
	{Hand1: []string{"HA", "SA", "DA", "HT", "S5"}, Hand2: []string{"HA", "SA", "DA", "SK", "HT"}},

	{Hand1: []string{"H3", "S4", "C5", "S6", "D7"}, Hand2: []string{"H2", "H3", "S4", "C5", "S6"}},
	{Hand1: []string{"HA", "H2", "H3", "S4", "C5"}, Hand2: []string{"H2", "H3", "S4", "C5", "H6"}},

	{Hand1: []string{"D3", "D6", "DT", "DK", "DA"}, Hand2: []string{"D3", "D6", "DT", "D2", "DQ"}},
	{Hand1: []string{"D3", "D6", "DT", "DJ", "DK"}, Hand2: []string{"D3", "D6", "DT", "DJ", "DK"}},
	{Hand1: []string{"D3", "D6", "DT", "D2", "D5"}, Hand2: []string{"D3", "D6", "DT", "DJ", "DA"}},

	{Hand1: []string{"HQ", "SQ", "DQ", "HT", "DT"}, Hand2: []string{"HQ", "SQ", "HT", "DT", "CT"}},
	{Hand1: []string{"HA", "SA", "DQ", "HQ", "SQ"}, Hand2: []string{"DA", "SA", "CQ", "HQ", "SQ"}},
	{Hand1: []string{"HQ", "SQ", "HT", "DT", "ST"}, Hand2: []string{"HQ", "SQ", "CQ", "HT", "DT"}},

	{Hand1: []string{"HT", "ST", "CT", "DT", "HA"}, Hand2: []string{"HT", "ST", "CT", "DT", "HK"}},
	{Hand1: []string{"S5", "D5", "C5", "H5", "HA"}, Hand2: []string{"S5", "D5", "C5", "H5", "HA"}},
	{Hand1: []string{"HT", "ST", "CT", "DT", "S8"}, Hand2: []string{"HT", "ST", "CT", "DT", "HK"}},

	{Hand1: []string{"H3", "H4", "H5", "H6", "H7"}, Hand2: []string{"H3", "H4", "H5", "H6", "H7"}},
	{Hand1: []string{"S6", "S7", "S8", "S9", "ST"}, Hand2: []string{"S7", "S8", "S9", "ST", "SJ"}},
	{Hand1: []string{"DT", "DJ", "DQ", "DK", "DA"}, Hand2: []string{"DT", "DJ", "DQ", "DK", "DA"}},
}

	for i, tc := range cases {
		h1, err := ParseCards(tc.Hand1)
		if err != nil {
			return "", fmt.Errorf("mode2 #%d hand1 parse: %w", i+1, err)
		}
		h2, err := ParseCards(tc.Hand2)
		if err != nil {
			return "", fmt.Errorf("mode2 #%d hand2 parse: %w", i+1, err)
		}

		h1 = sortCardsDesc(h1)
		h2 = sortCardsDesc(h2)

		v1 := eval5(h1)
		v2 := eval5(h2)

		result := "TIE"
		if v1.Rank > v2.Rank {
			result = "PLAYER 1"
		} else if v2.Rank > v1.Rank {
			result = "PLAYER 2"
		}

		out += fmt.Sprintf("\n#%02d\n", i+1)
		out += fmt.Sprintf("P1: %s => %s\n", cardsStr(h1), v1.Category.String())
		out += fmt.Sprintf("P2: %s => %s\n", cardsStr(h2), v2.Category.String())
		out += fmt.Sprintf("RESULT: %s\n", result)
	}

	return out, nil
}
