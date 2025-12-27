package main

import (
	"encoding/csv"
	"fmt"
	"math/rand"
	"os"
	"strconv"
)

func main() {
	file, err := os.Create("test_cases.csv")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	header := []string{
		"id", "tht_m", "rht_m", "eps", "sgm", "eno", "freq", "climate", "pol", "conf", "rel", "dist_m", "np", "step",
	}
	writer.Write(header)

	for i := 1; i <= 5000; i++ {
		np := rand.Intn(100) + 10        // 10 to 110 points
		step := rand.Float64()*500 + 100 // 100m to 600m step
		dist := float64(np) * step

		row := []string{
			strconv.Itoa(i),
			fmt.Sprintf("%.2f", rand.Float64()*900+5),      // 5m to 905m
			fmt.Sprintf("%.2f", rand.Float64()*900+5),      // 5m to 905m
			fmt.Sprintf("%.1f", rand.Float64()*80+1),       // 1 to 81
			fmt.Sprintf("%.4f", rand.Float64()*0.1+0.0001), // 0.0001 to 0.1
			fmt.Sprintf("%.1f", rand.Float64()*150+250),    // 250 to 400
			fmt.Sprintf("%.2f", rand.Float64()*19980+20),   // 20 to 20000 MHz
			strconv.Itoa(rand.Intn(7) + 1),                 // 1 to 7
			strconv.Itoa(rand.Intn(2)),                     // 0 or 1
			fmt.Sprintf("%.2f", rand.Float64()*0.98+0.01),  // 0.01 to 0.99
			fmt.Sprintf("%.2f", rand.Float64()*0.98+0.01),  // 0.01 to 0.99
			fmt.Sprintf("%.2f", dist),
			strconv.Itoa(np),
			fmt.Sprintf("%.2f", step),
		}

		// Also append elevations for the profile
		for j := 0; j <= np; j++ {
			row = append(row, fmt.Sprintf("%.1f", rand.Float64()*1000-100)) // -100 to 900m
		}

		writer.Write(row)
	}
	fmt.Println("Generated 5000 test cases in test_cases.csv")
}
