package main

import (
	"flag"
	"math"
)

func linearRegression(rows [][]float64) map[string]float64 {
	x := make([]float64, 0, len(rows))
	y := make([]float64, 0, len(rows))
	for _, row := range rows {
		if len(row) >= 2 {
			x = append(x, row[0])
			y = append(y, row[1])
		}
	}
	if len(x) < 2 {
		return map[string]float64{}
	}
	mx, my := mean(x), mean(y)
	numerator, denominator := 0.0, 0.0
	for index := range x {
		numerator += (x[index] - mx) * (y[index] - my)
		denominator += (x[index] - mx) * (x[index] - mx)
	}
	if denominator == 0 {
		return map[string]float64{}
	}
	slope := numerator / denominator
	intercept := my - slope*mx
	r := pearson(x, y)
	return map[string]float64{
		"slope":     math.Round(slope*10000) / 10000,
		"intercept": math.Round(intercept*10000) / 10000,
		"r_squared": math.Round(r*r*10000) / 10000,
	}
}

func main() {
	flagFile := flag.String("f", "", "input CSV")
	flag.Parse()
	outputJSON(linearRegression(readCSV(*flagFile)))
}
