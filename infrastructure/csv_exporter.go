package infrastructure

import (
	"encoding/csv"
	"os"
	"strconv"

	"pos-grading/application"
)

type CSVExporter struct{}

func (CSVExporter) Export(path string, results []application.Result) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	writer := csv.NewWriter(file)
	rows := [][]string{{"student_id", "name", "total"}}
	for _, result := range results {
		rows = append(rows, []string{
			strconv.Itoa(result.StudentID), result.Name, strconv.FormatFloat(result.Total, 'f', 2, 64),
		})
	}
	writeErr := writer.WriteAll(rows)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}
