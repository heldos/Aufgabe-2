package poker

import "fmt"

func BestOfSeven(hole []Card, board []Card) (HandValue, []Card, error) {
	if len(hole) != 2 {
		return HandValue{}, nil, fmt.Errorf("hole must have 2 cards")
	}
	if !(len(board) == 0 || len(board) == 3 || len(board) == 4 || len(board) == 5) {
		return HandValue{}, nil, fmt.Errorf("board must have 0,3,4,5 cards")
	}
	all := append(append([]Card{}, hole...), board...)
	if len(all) < 5 {
		return HandValue{}, nil, fmt.Errorf("need at least 5 total cards")
	}

	best := HandValue{Rank: -1}
	var used []Card
	n := len(all)
	for a := 0; a < n-4; a++ {
		for b := a + 1; b < n-3; b++ {
			for c := b + 1; c < n-2; c++ {
				for d := c + 1; d < n-1; d++ {
					for e := d + 1; e < n; e++ {
						five := []Card{all[a], all[b], all[c], all[d], all[e]}
						v := eval5(five)
						if v.Rank > best.Rank {
							best = v
							used = five
						}
					}
				}
			}
		}
	}
	return best, used, nil
}
