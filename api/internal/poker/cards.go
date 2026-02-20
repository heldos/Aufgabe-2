package poker

import "fmt"

func ParseCards(ss []string) ([]Card, error) {
	out := make([]Card, 0, len(ss))
	seen := map[string]bool{}
	for _, s := range ss {
		if len(s) != 2 {
			return nil, fmt.Errorf("invalid card: %q", s)
		}
		if seen[s] {
			return nil, fmt.Errorf("duplicate card: %q", s)
		}
		seen[s] = true

		var suit Suit
		switch s[0] {
		case 'C':
			suit = Clubs
		case 'D':
			suit = Diamonds
		case 'H':
			suit = Hearts
		case 'S':
			suit = Spades
		default:
			return nil, fmt.Errorf("invalid suit in %q", s)
		}

		var rank Rank
		switch s[1] {
		case '2', '3', '4', '5', '6', '7', '8', '9':
			rank = Rank(s[1] - '0')
		case 'T':
			rank = 10
		case 'J':
			rank = 11
		case 'Q':
			rank = 12
		case 'K':
			rank = 13
		case 'A':
			rank = 14
		default:
			return nil, fmt.Errorf("invalid rank in %q", s)
		}

		out = append(out, Card{S: suit, R: rank})
	}
	return out, nil
}

func CardToString(c Card) string {
	s := byte('C')
	switch c.S {
	case Clubs:
		s = 'C'
	case Diamonds:
		s = 'D'
	case Hearts:
		s = 'H'
	case Spades:
		s = 'S'
	}
	r := byte('2')
	switch c.R {
	case 2, 3, 4, 5, 6, 7, 8, 9:
		r = byte('0' + c.R)
	case 10:
		r = 'T'
	case 11:
		r = 'J'
	case 12:
		r = 'Q'
	case 13:
		r = 'K'
	case 14:
		r = 'A'
	}
	return string([]byte{s, r})
}

func CardsToStrings(cs []Card) []string {
	out := make([]string, 0, len(cs))
	for _, c := range cs {
		out = append(out, CardToString(c))
	}
	return out
}
