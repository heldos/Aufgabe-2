package poker

import (
	"fmt"
	"math/rand"
	"time"
)

func MonteCarloWinProb(hole []Card, board []Card, players int, sims int) (win, tie, lose float64, err error) {
	if len(hole) != 2 {
		return 0, 0, 0, fmt.Errorf("hole must have 2 cards")
	}
	if !(len(board) == 0 || len(board) == 3 || len(board) == 4 || len(board) == 5) {
		return 0, 0, 0, fmt.Errorf("board must have 0,3,4,5 cards")
	}
	if players < 2 || players > 10 {
		return 0, 0, 0, fmt.Errorf("players must be 2..10")
	}
	if sims <= 0 || sims > 200000 {
		return 0, 0, 0, fmt.Errorf("simulations must be 1..200000")
	}

	known := append(append([]Card{}, hole...), board...)
	deck := fullDeckExcluding(known)

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	w, t, l := 0, 0, 0

	for i := 0; i < sims; i++ {
		tmp := append([]Card{}, deck...)
		for j := len(tmp) - 1; j > 0; j-- {
			k := rng.Intn(j + 1)
			tmp[j], tmp[k] = tmp[k], tmp[j]
		}

		b := append([]Card{}, board...)
		need := 5 - len(b)
		b = append(b, tmp[:need]...)
		idx := need

		oppCount := players - 1
		bestOpp := HandValue{Rank: -1}
		for p := 0; p < oppCount; p++ {
			oh := []Card{tmp[idx], tmp[idx+1]}
			idx += 2
			ob, _, _ := BestOfSeven(oh, b)
			if ob.Rank > bestOpp.Rank {
				bestOpp = ob
			}
		}

		myBest, _, _ := BestOfSeven(hole, b)
		if myBest.Rank > bestOpp.Rank {
			w++
		} else if myBest.Rank == bestOpp.Rank {
			t++
		} else {
			l++
		}
	}

	return float64(w) / float64(sims), float64(t) / float64(sims), float64(l) / float64(sims), nil
}

func fullDeckExcluding(ex []Card) []Card {
	block := map[string]bool{}
	for _, c := range ex {
		block[CardToString(c)] = true
	}

	out := make([]Card, 0, 52)
	suits := []Suit{Clubs, Diamonds, Hearts, Spades}
	for _, s := range suits {
		for r := Rank(2); r <= 14; r++ {
			c := Card{S: s, R: r}
			if !block[CardToString(c)] {
				out = append(out, c)
			}
		}
	}
	return out
}
