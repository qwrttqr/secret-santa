package service

import (
	"log/slog"
	"math/rand"
)

type Pairs struct {
	log *slog.Logger
}

func (s *Pairs) GeneratePairs(userIds []int) map[int]int {
	n := len(userIds)
	pairs := make(map[int]int, n)

	if n < 2 {
		return pairs
	}

	rand.Shuffle(n, func(i, j int) {
		userIds[i], userIds[j] = userIds[j], userIds[i]
	})

	for i, v := range userIds {
		pairs[v] = userIds[(i+1)%n]
	}
	return pairs
}
