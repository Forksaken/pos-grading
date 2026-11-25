package domain

import (
	"math"
	"testing"
)

func testJournal(t *testing.T) *Journal {
	t.Helper()
	j := &Journal{}
	if _, err := j.AddStudent("Иван Петров"); err != nil {
		t.Fatal(err)
	}
	if _, err := j.AddCriterion("Домашнее задание", 10, 0.4); err != nil {
		t.Fatal(err)
	}
	if _, err := j.AddCriterion("Экзамен", 20, 0.6); err != nil {
		t.Fatal(err)
	}
	return j
}

func TestSetEvaluation(t *testing.T) {
	j := testJournal(t)
	for _, score := range []float64{0, 10, 8} {
		if err := j.SetEvaluation(1, 1, score); err != nil {
			t.Fatal(err)
		}
		grades := j.Evaluations()
		if len(grades) != 1 || grades[0].Score().Value() != score {
			t.Fatalf("оценка не была сохранена или исправлена: %v", grades)
		}
	}
	for _, tc := range []struct {
		name      string
		student   int
		criterion int
		score     float64
	}{
		{"выше максимума", 1, 1, 11},
		{"отрицательный балл", 1, 1, -1},
		{"нет критерия", 1, 99, 5},
		{"нет студента", 99, 1, 5},
		{"NaN", 1, 1, math.NaN()},
		{"бесконечность", 1, 1, math.Inf(1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := j.SetEvaluation(tc.student, tc.criterion, tc.score); err == nil {
				t.Fatal("ожидалась ошибка")
			}
			if grades := j.Evaluations(); len(grades) != 1 || grades[0].Score().Value() != 8 {
				t.Fatal("неудачная операция изменила журнал")
			}
		})
	}
}

func TestRemoveEvaluation(t *testing.T) {
	j := testJournal(t)
	if err := j.SetEvaluation(1, 1, 8); err != nil {
		t.Fatal(err)
	}
	if err := j.SetEvaluation(1, 2, 10); err != nil {
		t.Fatal(err)
	}
	if err := j.RemoveEvaluation(1, 1); err != nil {
		t.Fatal(err)
	}
	if grades := j.Evaluations(); len(grades) != 1 || grades[0].CriterionID() != 2 {
		t.Fatalf("неверные оценки после удаления: %v", grades)
	}
	for _, ids := range [][2]int{{1, 1}, {2, 1}, {1, 99}} {
		if err := j.RemoveEvaluation(ids[0], ids[1]); err == nil {
			t.Fatalf("ожидалась ошибка при удалении: %v", ids)
		}
	}
	if len(j.Evaluations()) != 1 {
		t.Fatal("неудачное удаление изменило журнал")
	}
}

func TestJournalInvariants(t *testing.T) {
	j := &Journal{}
	if _, err := j.AddStudent("  "); err == nil {
		t.Fatal("пустое имя принято")
	}
	for _, tc := range []struct {
		name        string
		max, weight float64
	}{
		{"", 10, 1}, {"ДЗ", 0, 1}, {"ДЗ", -1, 1},
		{"ДЗ", 10, 0}, {"ДЗ", 10, -0.1}, {"ДЗ", 10, 1.1},
		{"ДЗ", math.Inf(1), 1}, {"ДЗ", 10, math.NaN()},
	} {
		if _, err := j.AddCriterion(tc.name, tc.max, tc.weight); err == nil {
			t.Fatalf("принят некорректный критерий: %+v", tc)
		}
	}
	j = testJournal(t)
	if _, err := j.AddCriterion("Лишний", 10, 0.1); err == nil {
		t.Fatal("сумма весов больше 1 принята")
	}
	criteria := j.Criteria()
	criteria[0].MaxScore = -1
	if j.Criteria()[0].MaxScore != 10 {
		t.Fatal("внешнее изменение нарушило инвариант журнала")
	}
}

func TestFinalCalculator(t *testing.T) {
	j := testJournal(t)
	if _, err := j.AddStudent("Анна Соколова"); err != nil {
		t.Fatal(err)
	}
	if err := j.SetEvaluation(1, 1, 8); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		strategy CalculationStrategy
		student  int
		want     float64
	}{
		{"весь рубрикатор", AllCriteria{}, 1, 3.2},
		{"только выставленные", GradedOnly{}, 1, 8},
		{"нет оценок, весь рубрикатор", AllCriteria{}, 2, 0},
		{"нет оценок, только выставленные", GradedOnly{}, 2, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := (FinalCalculator{Strategy: tc.strategy}).Calculate(j, tc.student)
			if err != nil || math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("получено %g, %v; ожидалось %g", got, err, tc.want)
			}
		})
	}
	if err := j.SetEvaluation(1, 2, 10); err != nil {
		t.Fatal(err)
	}
	for _, strategy := range []CalculationStrategy{AllCriteria{}, GradedOnly{}} {
		got, err := (FinalCalculator{Strategy: strategy}).Calculate(j, 1)
		if err != nil || math.Abs(got-6.2) > 1e-9 {
			t.Fatalf("получено %g, %v; ожидалось 6.2", got, err)
		}
	}
}

func TestFinalCalculatorInvalidRubric(t *testing.T) {
	j := &Journal{}
	if _, err := j.AddStudent("Иван"); err != nil {
		t.Fatal(err)
	}
	calculator := FinalCalculator{}
	if _, err := calculator.Calculate(j, 1); err == nil {
		t.Fatal("пустой рубрикатор принят")
	}
	if _, err := j.AddCriterion("ДЗ", 10, 0.4); err != nil {
		t.Fatal(err)
	}
	if _, err := calculator.Calculate(j, 1); err == nil {
		t.Fatal("незавершённый рубрикатор принят")
	}
	if _, err := calculator.Calculate(testJournal(t), 99); err == nil {
		t.Fatal("итог рассчитан для отсутствующего студента")
	}
}
