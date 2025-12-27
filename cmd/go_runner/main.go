package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"

	"github.com/VA7DBI/go-itm/pkg/itm"
)

func main() {
	infile, err := os.Open("test_cases.csv")
	if err != nil {
		panic(err)
	}
	defer infile.Close()

	reader := csv.NewReader(infile)
	reader.FieldsPerRecord = -1
	_, err = reader.Read() // skip header

	outfile, err := os.Create("results_go.csv")
	if err != nil {
		panic(err)
	}
	defer outfile.Close()

	writer := csv.NewWriter(outfile)
	defer writer.Flush()

	writer.Write([]string{"id", "dbLoss", "errNum"})

	count := 0
	for {
		row, err := reader.Read()
		if err != nil {
			break
		}

		id := row[0]
		tht_m, _ := strconv.ParseFloat(row[1], 64)
		rht_m, _ := strconv.ParseFloat(row[2], 64)
		eps, _ := strconv.ParseFloat(row[3], 64)
		sgm, _ := strconv.ParseFloat(row[4], 64)
		eno, _ := strconv.ParseFloat(row[5], 64)
		freq, _ := strconv.ParseFloat(row[6], 64)
		climate, _ := strconv.Atoi(row[7])
		pol, _ := strconv.Atoi(row[8])
		conf, _ := strconv.ParseFloat(row[9], 64)
		rel, _ := strconv.ParseFloat(row[10], 64)
		np, _ := strconv.Atoi(row[12])
		step, _ := strconv.ParseFloat(row[13], 64)

		pfl := make([]float64, np+3)
		pfl[0] = float64(np)
		pfl[1] = step
		for i := 0; i <= np; i++ {
			pfl[i+2], _ = strconv.ParseFloat(row[14+i], 64)
		}

		loss, errNum := itm.PointToPoint(pfl, tht_m, rht_m, eps, sgm, eno, freq, climate, pol, conf, rel)

		writer.Write([]string{
			id,
			fmt.Sprintf("%.10f", loss),
			strconv.Itoa(errNum),
		})

		count++
		if count%500 == 0 {
			fmt.Printf("Processed %d cases in Go...\n", count)
		}
	}

	fmt.Printf("Go Processing complete. %d cases processed.\n", count)
}
