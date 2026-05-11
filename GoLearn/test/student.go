package main

type Student struct {
	Name   string
	Scores []float64
}

func AverageScore(s Student) float64 {
	total := 0.0

	for _, value := range s.Scores {
		total += value
	}

	avg := total / float64(len(s.Scores))

	return avg
}

type Score struct {
	Scores []float64
}
