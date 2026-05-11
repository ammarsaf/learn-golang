package main

import "testing"

func TestAverageScore(t *testing.T) {

	tests := []struct {
		name     string
		student  Student
		expected float64
	}{
		{
			name:     "1 digit",
			student:  Student{Name: "Jack", Scores: []float64{1.0, 1.0, 1.0}},
			expected: 1.0,
		},
		{
			name:     "2 digit",
			student:  Student{Name: "Bro", Scores: []float64{10.0, 10.0, 10.0}},
			expected: 10.0,
		},
		{
			name:     "3 digit",
			student:  Student{Name: "Bro", Scores: []float64{100.0, 100.0, 100.0}},
			expected: 100.0,
		}}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				got := AverageScore(tt.student)
				if got != tt.expected {
					t.Errorf("AverageScore(%v) == %f; want %f", tt.student.Scores, got, tt.expected)
				}
			},
		)
	}
}
