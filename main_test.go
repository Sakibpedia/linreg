package main

import (
	"testing"
)

func TestLinearRegressionExactLine(t *testing.T) {
	rows := [][]float64{{1, 3}, {2, 5}, {3, 7}, {4, 9}}
	result := linearRegression(rows)
	if result["slope"] != 2 || result["intercept"] != 1 {
		t.Fatalf("bad fit: %v", result)
	}
	if result["r_squared"] < 0.999 {
		t.Fatalf("bad r squared: %v", result)
	}
}

func TestLinearRegressionTooSmall(t *testing.T) {
	if len(linearRegression([][]float64{{1, 2}})) != 0 {
		t.Fatal("one point cannot define a regression")
	}
}
