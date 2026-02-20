package httpapi

import (
	"encoding/json"
	"net/http"

	"poker/api/internal/poker"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

func NewRouter() http.Handler {
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET","POST","OPTIONS"},
		AllowedHeaders: []string{"*"},
	}))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	r.Post("/evaluate", evaluate)
	r.Post("/compare", compare)
	r.Post("/probability", probability)

	return r
}

type EvaluateReq struct {
	Hole  []string `json:"hole"`
	Board []string `json:"board"`
}
type EvaluateResp struct {
	Category  string   `json:"category"`
	BestHand  string   `json:"bestHand"`
	Rank      int64    `json:"rank"`
	CardsUsed []string `json:"cardsUsed"`
}

func evaluate(w http.ResponseWriter, r *http.Request) {
	var req EvaluateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest); return
	}
	hole, err := poker.ParseCards(req.Hole)
	if err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }
	board, err := poker.ParseCards(req.Board)
	if err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }

	best, used, err := poker.BestOfSeven(hole, board)
	if err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }

	writeJSON(w, EvaluateResp{
		Category: best.Category.String(),
		BestHand: best.String(),
		Rank: best.Rank,
		CardsUsed: poker.CardsToStrings(used),
	})
}

type CompareReq struct {
	P1    []string `json:"p1"`
	P2    []string `json:"p2"`
	Board []string `json:"board"`
}
type CompareResp struct {
	Winner string       `json:"winner"` // p1, p2, tie
	P1     EvaluateResp `json:"p1"`
	P2     EvaluateResp `json:"p2"`
}

func compare(w http.ResponseWriter, r *http.Request) {
	var req CompareReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest); return
	}

	p1, err := poker.ParseCards(req.P1)
	if err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }
	p2, err := poker.ParseCards(req.P2)
	if err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }
	board, err := poker.ParseCards(req.Board)
	if err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }

	b1, u1, err := poker.BestOfSeven(p1, board)
	if err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }
	b2, u2, err := poker.BestOfSeven(p2, board)
	if err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }

	winner := "tie"
	if b1.Rank > b2.Rank { winner = "p1" }
	if b2.Rank > b1.Rank { winner = "p2" }

	writeJSON(w, CompareResp{
		Winner: winner,
		P1: EvaluateResp{Category: b1.Category.String(), BestHand: b1.String(), Rank: b1.Rank, CardsUsed: poker.CardsToStrings(u1)},
		P2: EvaluateResp{Category: b2.Category.String(), BestHand: b2.String(), Rank: b2.Rank, CardsUsed: poker.CardsToStrings(u2)},
	})
}

type ProbReq struct {
	Hole        []string `json:"hole"`
	Board       []string `json:"board"`
	Players     int      `json:"players"`
	Simulations int      `json:"simulations"`
}
type ProbResp struct {
	Win  float64 `json:"win"`
	Tie  float64 `json:"tie"`
	Lose float64 `json:"lose"`
}

func probability(w http.ResponseWriter, r *http.Request) {
	var req ProbReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest); return
	}
	hole, err := poker.ParseCards(req.Hole)
	if err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }
	board, err := poker.ParseCards(req.Board)
	if err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }

	win, tie, lose, err := poker.MonteCarloWinProb(hole, board, req.Players, req.Simulations)
	if err != nil { http.Error(w, err.Error(), http.StatusBadRequest); return }

	writeJSON(w, ProbResp{Win: win, Tie: tie, Lose: lose})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
