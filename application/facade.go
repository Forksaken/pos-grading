package application

import "pos-grading/domain"

type Result struct {
	StudentID int
	Name      string
	Total     float64
}

type ResultExporter interface {
	Export(path string, results []Result) error
}

type Facade struct {
	repository domain.Repository
	exporter   ResultExporter
	calculator domain.FinalCalculator
}

func NewFacade(repository domain.Repository, exporter ResultExporter, calculator domain.FinalCalculator) *Facade {
	return &Facade{repository: repository, exporter: exporter, calculator: calculator}
}

func (f *Facade) AddStudent(name string) (domain.Student, error) {
	j, err := f.repository.Load()
	if err != nil {
		return domain.Student{}, err
	}
	student, err := j.AddStudent(name)
	if err != nil {
		return domain.Student{}, err
	}
	return student, f.repository.Save(j)
}

func (f *Facade) Students() ([]domain.Student, error) {
	j, err := f.repository.Load()
	if err != nil {
		return nil, err
	}
	return j.Students(), nil
}

func (f *Facade) AddCriterion(name string, max, weight float64) (domain.Criterion, error) {
	j, err := f.repository.Load()
	if err != nil {
		return domain.Criterion{}, err
	}
	criterion, err := j.AddCriterion(name, max, weight)
	if err != nil {
		return domain.Criterion{}, err
	}
	return criterion, f.repository.Save(j)
}

func (f *Facade) Criteria() ([]domain.Criterion, error) {
	j, err := f.repository.Load()
	if err != nil {
		return nil, err
	}
	return j.Criteria(), nil
}

func (f *Facade) SetEvaluation(studentID, criterionID int, score float64) error {
	j, err := f.repository.Load()
	if err != nil {
		return err
	}
	if err := j.SetEvaluation(studentID, criterionID, score); err != nil {
		return err
	}
	return f.repository.Save(j)
}

func (f *Facade) RemoveEvaluation(studentID, criterionID int) error {
	j, err := f.repository.Load()
	if err != nil {
		return err
	}
	if err := j.RemoveEvaluation(studentID, criterionID); err != nil {
		return err
	}
	return f.repository.Save(j)
}

func (f *Facade) Evaluations(studentID int) ([]domain.Evaluation, error) {
	j, err := f.repository.Load()
	if err != nil {
		return nil, err
	}
	if _, err := j.Student(studentID); err != nil {
		return nil, err
	}
	var result []domain.Evaluation
	for _, evaluation := range j.Evaluations() {
		if evaluation.StudentID() == studentID {
			result = append(result, evaluation)
		}
	}
	return result, nil
}

func (f *Facade) SetStrategy(strategy domain.CalculationStrategy) {
	f.calculator.Strategy = strategy
}

func (f *Facade) Results() ([]Result, error) {
	j, err := f.repository.Load()
	if err != nil {
		return nil, err
	}
	var results []Result
	for _, student := range j.Students() {
		total, err := f.calculator.Calculate(j, student.ID)
		if err != nil {
			return nil, err
		}
		results = append(results, Result{StudentID: student.ID, Name: student.Name, Total: total})
	}
	return results, nil
}

func (f *Facade) ExportCSV(path string) error {
	results, err := f.Results()
	if err != nil {
		return err
	}
	return f.exporter.Export(path, results)
}
