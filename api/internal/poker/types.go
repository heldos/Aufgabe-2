package poker

type Suit uint8
type Rank uint8

const (
	Clubs Suit = iota
	Diamonds
	Hearts
	Spades
)

type Card struct {
	S Suit
	R Rank
}

type Category int

const (
	HighCard Category = iota
	OnePair
	TwoPair
	Trips
	Straight
	Flush
	FullHouse
	Quads
	StraightFlush
)

func (c Category) String() string {
	switch c {
	case HighCard:
		return "high_card"
	case OnePair:
		return "one_pair"
	case TwoPair:
		return "two_pair"
	case Trips:
		return "three_of_a_kind"
	case Straight:
		return "straight"
	case Flush:
		return "flush"
	case FullHouse:
		return "full_house"
	case Quads:
		return "four_of_a_kind"
	case StraightFlush:
		return "straight_flush"
	default:
		return "unknown"
	}
}

type HandValue struct {
	Category Category
	Rank     int64 // larger is better
}

func (h HandValue) String() string { return h.Category.String() }
