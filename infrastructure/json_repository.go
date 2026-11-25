package infrastructure

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"pos-grading/domain"
)

type JSONRepository struct {
	Path string
}

type evaluationData struct {
	StudentID   int     `json:"student_id"`
	CriterionID int     `json:"criterion_id"`
	Score       float64 `json:"score"`
}

type journalData struct {
	Students    []domain.Student   `json:"students"`
	Criteria    []domain.Criterion `json:"criteria"`
	Evaluations []evaluationData   `json:"evaluations"`
}

func (r *JSONRepository) Load() (*domain.Journal, error) {
	content, err := os.ReadFile(r.Path)
	if os.IsNotExist(err) {
		return &domain.Journal{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("не удалось прочитать JSON: %w", err)
	}
	j, err := restoreJournal(content)
	if err != nil {
		return nil, fmt.Errorf("некорректные данные в %s: %w", r.Path, err)
	}
	return j, nil
}

func restoreJournal(content []byte) (*domain.Journal, error) {
	var data *journalData
	if err := json.Unmarshal(content, &data); err != nil {
		return nil, err
	}
	if data == nil {
		return nil, fmt.Errorf("ожидался объект журнала")
	}
	j := &domain.Journal{}
	for _, saved := range data.Students {
		student, err := j.AddStudent(saved.Name)
		if err != nil {
			return nil, err
		}
		if student.ID != saved.ID {
			return nil, fmt.Errorf("нарушен порядок ID студентов")
		}
	}
	for _, saved := range data.Criteria {
		criterion, err := j.AddCriterion(saved.Name, saved.MaxScore, saved.Weight)
		if err != nil {
			return nil, err
		}
		if criterion.ID != saved.ID {
			return nil, fmt.Errorf("нарушен порядок ID критериев")
		}
	}
	for _, saved := range data.Evaluations {
		if err := j.SetEvaluation(saved.StudentID, saved.CriterionID, saved.Score); err != nil {
			return nil, err
		}
	}
	if len(j.Evaluations()) != len(data.Evaluations) {
		return nil, fmt.Errorf("повторяющиеся оценки")
	}
	return j, nil
}

func (r *JSONRepository) Save(j *domain.Journal) error {
	data := journalData{Students: j.Students(), Criteria: j.Criteria(), Evaluations: []evaluationData{}}
	for _, evaluation := range j.Evaluations() {
		data.Evaluations = append(data.Evaluations, evaluationData{
			StudentID: evaluation.StudentID(), CriterionID: evaluation.CriterionID(), Score: evaluation.Score().Value(),
		})
	}
	content, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(r.Path), ".pos-*.json")
	if err != nil {
		return fmt.Errorf("не удалось создать файл JSON: %w", err)
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(content)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Rename(file.Name(), r.Path); err != nil {
		return fmt.Errorf("не удалось сохранить JSON: %w", err)
	}
	return nil
}
