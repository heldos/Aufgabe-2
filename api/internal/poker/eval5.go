package poker

import "sort"

func eval5(cards []Card) HandValue {
	cnt := map[Rank]int{}
	suitCnt := map[Suit]int{}
	rs := make([]Rank, 0, 5)
	for _, c := range cards {
		cnt[c.R]++
		suitCnt[c.S]++
		rs = append(rs, c.R)
	}
	sort.Slice(rs, func(i, j int) bool { return rs[i] > rs[j] })

	isFlush := false
	for _, v := range suitCnt {
		if v == 5 {
			isFlush = true
			break
		}
	}

	uniq := uniqueRanksDesc(rs)
	isStraight := false
	highStraight := Rank(0)
	if len(uniq) == 5 {
		if uniq[0]-uniq[4] == 4 {
			isStraight = true
			highStraight = uniq[0]
		} else if uniq[0] == 14 && uniq[1] == 5 && uniq[2] == 4 && uniq[3] == 3 && uniq[4] == 2 {
			isStraight = true
			highStraight = 5
		}
	}

	type grp struct{ r Rank; n int }
	grps := make([]grp, 0, len(cnt))
	for r, n := range cnt {
		grps = append(grps, grp{r, n})
	}
	sort.Slice(grps, func(i, j int) bool {
		if grps[i].n != grps[j].n {
			return grps[i].n > grps[j].n
		}
		return grps[i].r > grps[j].r
	})

	pack := func(cat Category, parts ...int64) HandValue {
		val := int64(cat) * 10000000000
		mults := []int64{100000000, 1000000, 10000, 100, 1}
		for i := 0; i < len(parts) && i < len(mults); i++ {
			val += parts[i] * mults[i]
		}
		return HandValue{Category: cat, Rank: val}
	}

	if isStraight && isFlush {
		return pack(StraightFlush, int64(highStraight))
	}
	if grps[0].n == 4 {
		quad := grps[0].r
		k := highestExcept(rs, quad)
		return pack(Quads, int64(quad), int64(k))
	}
	if grps[0].n == 3 && grps[1].n == 2 {
		return pack(FullHouse, int64(grps[0].r), int64(grps[1].r))
	}
	if isFlush {
		return pack(Flush, int64(rs[0]), int64(rs[1]), int64(rs[2]), int64(rs[3]), int64(rs[4]))
	}
	if isStraight {
		return pack(Straight, int64(highStraight))
	}
	if grps[0].n == 3 {
		tr := grps[0].r
		k1, k2 := top2Except(rs, tr)
		return pack(Trips, int64(tr), int64(k1), int64(k2))
	}
	if grps[0].n == 2 && grps[1].n == 2 {
		hi := grps[0].r
		lo := grps[1].r
		if lo > hi {
			hi, lo = lo, hi
		}
		k := highestExcept2(rs, hi, lo)
		return pack(TwoPair, int64(hi), int64(lo), int64(k))
	}
	if grps[0].n == 2 {
		p := grps[0].r
		k := top3Except(rs, p)
		return pack(OnePair, int64(p), int64(k[0]), int64(k[1]), int64(k[2]))
	}
	return pack(HighCard, int64(rs[0]), int64(rs[1]), int64(rs[2]), int64(rs[3]), int64(rs[4]))
}

func uniqueRanksDesc(rs []Rank) []Rank {
	m := map[Rank]bool{}
	out := make([]Rank, 0, len(rs))
	for _, r := range rs {
		if !m[r] {
			m[r] = true
			out = append(out, r)
		}
	}
	return out
}
func highestExcept(rs []Rank, a Rank) Rank {
	for _, r := range rs {
		if r != a {
			return r
		}
	}
	return 0
}
func highestExcept2(rs []Rank, a, b Rank) Rank {
	for _, r := range rs {
		if r != a && r != b {
			return r
		}
	}
	return 0
}
func top2Except(rs []Rank, a Rank) (Rank, Rank) {
	out := make([]Rank, 0, 2)
	for _, r := range rs {
		if r != a {
			out = append(out, r)
			if len(out) == 2 {
				break
			}
		}
	}
	return out[0], out[1]
}
func top3Except(rs []Rank, a Rank) []Rank {
	out := make([]Rank, 0, 3)
	for _, r := range rs {
		if r != a {
			out = append(out, r)
			if len(out) == 3 {
				break
			}
		}
	}
	return out
}
