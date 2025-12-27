package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"strconv"
)

type Result struct {
	loss   float64
	errNum int
}

func main() {
	goResults := readResults("results_go.csv")
	cppResults := readResults("results_cpp.csv")

	if len(goResults) != len(cppResults) {
		fmt.Printf("Warning: Results length mismatch! Go: %d, C++: %d\n", len(goResults), len(cppResults))
	}

	var totalDiff float64
	var maxDiff float64
	var maxDiffID string
	var matchCount int
	var errMismatchCount int
	var count int

	for id, goRes := range goResults {
		cppRes, ok := cppResults[id]
		if !ok {
			continue
		}

		diff := math.Abs(goRes.loss - cppRes.loss)
		totalDiff += diff * diff
		if diff > maxDiff {
			maxDiff = diff
			maxDiffID = id
		}

		if diff < 1e-9 {
			matchCount++
		}

		if goRes.errNum != cppRes.errNum {
			errMismatchCount++
		}

		count++
	}

	rmse := math.Sqrt(totalDiff / float64(count))

	fmt.Printf("--- ITM Comparison Report ---\n")
	fmt.Printf("Total test cases compared: %d\n", count)
	fmt.Printf("Identical results (<1e-9): %d (%.2f%%)\n", matchCount, 100.0*float64(matchCount)/float64(count))
	fmt.Printf("Root Mean Square Error:    %.10f dB\n", rmse)
	fmt.Printf("Maximum Deviation:         %.10f dB (ID: %s)\n", maxDiff, maxDiffID)
	fmt.Printf("Error Code Mismatches:     %d\n", errMismatchCount)

	if maxDiff > 0.01 {
		fmt.Printf("\nCAUTION: Significant divergence detected! Max diff exceeds 0.01 dB.\n")
	} else if rmse < 1e-6 {
		fmt.Printf("\nSUCCESS: Go implementation perfectly matches C++ reference within numerical precision.\n")
	} else {
		fmt.Printf("\nACCEPTABLE: Go implementation matches C++ reference with minor numerical noise.\n")
	}
}

func readResults(filename string) map[string]Result {
	f, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	_, _ = reader.Read() // skip header

	results := make(map[string]Result)
	for {
		row, err := reader.Read()
		if err != nil {
			break
		}
		id := row[0]
		loss, _ := strconv.ParseFloat(row[1], 64)
		errNum, _ := strconv.Atoi(row[2])
		results[id] = Result{loss: loss, errNum: errNum}
	}
	return results
}
