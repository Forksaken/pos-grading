package infrastructure

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"pos-grading/application"
	"pos-grading/domain"
)

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	repository := &JSONRepository{Path: path}
	j, err := repository.Load()
	if err != nil || len(j.Students()) != 0 {
		t.Fatalf("новый журнал: %v, %v", j, err)
	}
	if _, err := j.AddStudent("Иван, Петров"); err != nil {
		t.Fatal(err)
	}
	if _, err := j.AddCriterion("ДЗ", 10, 1); err != nil {
		t.Fatal(err)
	}
	for _, score := range []float64{8, 9} {
		if err := j.SetEvaluation(1, 1, score); err != nil {
			t.Fatal(err)
		}
		if err := repository.Save(j); err != nil {
			t.Fatal(err)
		}
		loaded, err := (&JSONRepository{Path: path}).Load()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(j, loaded) {
			t.Fatalf("данные изменились после загрузки: %+v", loaded)
		}
	}
	app := application.NewFacade(repository, CSVExporter{}, domain.FinalCalculator{})
	if err := app.SetEvaluation(1, 1, 11); err == nil {
		t.Fatal("фасад принял некорректную оценку")
	}
	csvPath := filepath.Join(t.TempDir(), "results.csv")
	if err := app.ExportCSV(csvPath); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(csvPath)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	want := [][]string{{"student_id", "name", "total"}, {"1", "Иван, Петров", "9.00"}}
	if err != nil || !reflect.DeepEqual(rows, want) {
		t.Fatalf("неверный CSV: %v, %v", rows, err)
	}
}

func TestRemoveEvaluationAndSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	repository := &JSONRepository{Path: path}
	app := application.NewFacade(repository, CSVExporter{}, domain.FinalCalculator{})
	if _, err := app.AddStudent("Иван"); err != nil {
		t.Fatal(err)
	}
	if _, err := app.AddCriterion("ДЗ", 10, 1); err != nil {
		t.Fatal(err)
	}
	if err := app.SetEvaluation(1, 1, 8); err != nil {
		t.Fatal(err)
	}
	if err := app.RemoveEvaluation(1, 1); err != nil {
		t.Fatal(err)
	}
	grades, err := app.Evaluations(1)
	if err != nil || len(grades) != 0 {
		t.Fatalf("оценка осталась после удаления: %v, %v", grades, err)
	}
	results, err := app.Results()
	if err != nil || len(results) != 1 || results[0].Total != 0 {
		t.Fatalf("неверный итог: %v, %v", results, err)
	}
	loaded, err := repository.Load()
	if err != nil || len(loaded.Evaluations()) != 0 {
		t.Fatalf("удаление не сохранилось: %v, %v", loaded, err)
	}
}

func TestLoadInvalidData(t *testing.T) {
	for _, content := range []string{
		`{`,
		`null`,
		`{"students":[{"ID":1,"Name":"Иван"}],"criteria":[{"ID":1,"Name":"ДЗ","MaxScore":10,"Weight":1}],"evaluations":[{"student_id":1,"criterion_id":1,"score":11}]}`,
		`{"students":[{"ID":1,"Name":"Иван"}],"evaluations":[{"student_id":1,"criterion_id":99,"score":5}]}`,
	} {
		path := filepath.Join(t.TempDir(), "data.json")
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := (&JSONRepository{Path: path}).Load(); err == nil {
			t.Fatalf("некорректный JSON принят: %s", content)
		}
	}
}
