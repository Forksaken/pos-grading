package domain

import (
	"fmt"
	"math"
	"strings"
)

type Student struct {
	ID   int
	Name string
}

type Criterion struct {
	ID       int
	Name     string
	MaxScore float64
	Weight   float64
}

type Score struct {
	value float64
}

func NewScore(value, max float64) (Score, error) {
	if !finite(max) || max <= 0 || !finite(value) || value < 0 || value > max {
		return Score{}, fmt.Errorf("балл должен быть от 0 до %g", max)
	}
	return Score{value: value}, nil
}

func (s Score) Value() float64 { return s.value }

type Evaluation struct {
	studentID   int
	criterionID int
	score       Score
}

func (e Evaluation) StudentID() int   { return e.studentID }
func (e Evaluation) CriterionID() int { return e.criterionID }
func (e Evaluation) Score() Score     { return e.score }

type Journal struct {
	students    []Student
	criteria    []Criterion
	evaluations []Evaluation
}

func (j *Journal) Students() []Student       { return append([]Student{}, j.students...) }
func (j *Journal) Criteria() []Criterion     { return append([]Criterion{}, j.criteria...) }
func (j *Journal) Evaluations() []Evaluation { return append([]Evaluation{}, j.evaluations...) }

func (j *Journal) Student(id int) (Student, error) {
	for _, student := range j.students {
		if student.ID == id {
			return student, nil
		}
	}
	return Student{}, fmt.Errorf("студент с ID %d не найден", id)
}

func (j *Journal) Criterion(id int) (Criterion, error) {
	for _, criterion := range j.criteria {
		if criterion.ID == id {
			return criterion, nil
		}
	}
	return Criterion{}, fmt.Errorf("критерий с ID %d не найден", id)
}

func (j *Journal) AddStudent(name string) (Student, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Student{}, fmt.Errorf("имя студента не должно быть пустым")
	}
	student := Student{ID: len(j.students) + 1, Name: name}
	j.students = append(j.students, student)
	return student, nil
}

func (j *Journal) AddCriterion(name string, max, weight float64) (Criterion, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Criterion{}, fmt.Errorf("название критерия не должно быть пустым")
	}
	if !finite(max) || max <= 0 {
		return Criterion{}, fmt.Errorf("максимальный балл должен быть положительным числом")
	}
	if !finite(weight) || weight <= 0 || weight > 1 {
		return Criterion{}, fmt.Errorf("вес должен быть больше 0 и не больше 1")
	}
	total := weight
	for _, criterion := range j.criteria {
		total += criterion.Weight
	}
	if total > 1+1e-9 {
		return Criterion{}, fmt.Errorf("сумма весов не должна превышать 1")
	}
	criterion := Criterion{ID: len(j.criteria) + 1, Name: name, MaxScore: max, Weight: weight}
	j.criteria = append(j.criteria, criterion)
	return criterion, nil
}

func NewEvaluation(j *Journal, studentID, criterionID int, value float64) (Evaluation, error) {
	if _, err := j.Student(studentID); err != nil {
		return Evaluation{}, err
	}
	criterion, err := j.Criterion(criterionID)
	if err != nil {
		return Evaluation{}, err
	}
	score, err := NewScore(value, criterion.MaxScore)
	if err != nil {
		return Evaluation{}, err
	}
	return Evaluation{studentID: studentID, criterionID: criterionID, score: score}, nil
}

func (j *Journal) SetEvaluation(studentID, criterionID int, value float64) error {
	evaluation, err := NewEvaluation(j, studentID, criterionID, value)
	if err != nil {
		return err
	}
	for i, old := range j.evaluations {
		if old.studentID == studentID && old.criterionID == criterionID {
			j.evaluations[i] = evaluation
			return nil
		}
	}
	j.evaluations = append(j.evaluations, evaluation)
	return nil
}

func (j *Journal) RemoveEvaluation(studentID, criterionID int) error {
	if _, err := j.Student(studentID); err != nil {
		return err
	}
	if _, err := j.Criterion(criterionID); err != nil {
		return err
	}
	for i, evaluation := range j.evaluations {
		if evaluation.studentID == studentID && evaluation.criterionID == criterionID {
			j.evaluations = append(j.evaluations[:i], j.evaluations[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("оценка не найдена")
}

func finite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }

type Repository interface {
	Load() (*Journal, error)
	Save(*Journal) error
}
