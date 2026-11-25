package domain

import (
	"fmt"
	"math"
)

type CalculationStrategy interface {
	Calculate(criteria []Criterion, evaluations []Evaluation) float64
}

type AllCriteria struct{}

func (AllCriteria) Calculate(criteria []Criterion, evaluations []Evaluation) float64 {
	return weightedTotal(criteria, evaluations, false)
}

type GradedOnly struct{}

func (GradedOnly) Calculate(criteria []Criterion, evaluations []Evaluation) float64 {
	return weightedTotal(criteria, evaluations, true)
}

func weightedTotal(criteria []Criterion, evaluations []Evaluation, onlyGraded bool) float64 {
	scores := make(map[int]float64)
	for _, evaluation := range evaluations {
		scores[evaluation.criterionID] = evaluation.score.Value()
	}
	var sum, weights float64
	for _, criterion := range criteria {
		score, exists := scores[criterion.ID]
		if onlyGraded && !exists {
			continue
		}
		sum += score / criterion.MaxScore * criterion.Weight
		weights += criterion.Weight
	}
	if weights == 0 {
		return 0
	}
	return 10 * sum / weights
}

type FinalCalculator struct {
	Strategy CalculationStrategy
}

func (c FinalCalculator) Calculate(j *Journal, studentID int) (float64, error) {
	if _, err := j.Student(studentID); err != nil {
		return 0, err
	}
	var weight float64
	for _, criterion := range j.criteria {
		weight += criterion.Weight
	}
	if len(j.criteria) == 0 || math.Abs(weight-1) > 1e-9 {
		return 0, fmt.Errorf("для расчёта итога сумма весов критериев должна быть 1 (сейчас %g)", weight)
	}
	var evaluations []Evaluation
	for _, evaluation := range j.evaluations {
		if evaluation.studentID == studentID {
			evaluations = append(evaluations, evaluation)
		}
	}
	strategy := c.Strategy
	if strategy == nil {
		strategy = AllCriteria{}
	}
	return strategy.Calculate(j.Criteria(), evaluations), nil
}
