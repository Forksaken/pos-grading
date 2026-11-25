package infrastructure

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"pos-grading/application"
	"pos-grading/domain"
)

type Console struct {
	app     *application.Facade
	scanner *bufio.Scanner
	out     io.Writer
}

func NewConsole(app *application.Facade, in io.Reader, out io.Writer) *Console {
	return &Console{app: app, scanner: bufio.NewScanner(in), out: out}
}

func (c *Console) Run() error {
	fmt.Fprintln(c.out, "ПОС. Итог: 0–10. Пропущенные оценки считаются нулём.")
	for {
		fmt.Fprintln(c.out, "\n1 — Добавить студента\n2 — Студенты\n3 — Добавить критерий\n4 — Критерии\n5 — Выставить / исправить оценку\n6 — Оценки студента\n7 — Итоги\n8 — Экспорт в results.csv\n9 — Правило расчёта\n10 — Удалить оценку\n0 — Выход")
		command, err := c.read("Команда: ")
		if errors.Is(err, io.EOF) || command == "0" {
			return nil
		}
		if err != nil {
			return err
		}
		if err := c.execute(command); err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			fmt.Fprintln(c.out, "Ошибка:", err)
		}
	}
}

func (c *Console) execute(command string) error {
	switch command {
	case "1":
		name, err := c.read("Имя студента: ")
		if err != nil {
			return err
		}
		student, err := c.app.AddStudent(name)
		if err != nil {
			return err
		}
		fmt.Fprintf(c.out, "Студент добавлен, ID: %d\n", student.ID)
	case "2":
		students, err := c.app.Students()
		if err != nil {
			return err
		}
		fmt.Fprintf(c.out, "Студентов: %d\n", len(students))
		for _, student := range students {
			fmt.Fprintf(c.out, "%d: %s\n", student.ID, student.Name)
		}
	case "3":
		name, err := c.read("Название критерия: ")
		if err != nil {
			return err
		}
		max, err := c.number("Максимальный балл: ")
		if err != nil {
			return err
		}
		weight, err := c.number("Вес (например, 0.4; общая сумма — 1): ")
		if err != nil {
			return err
		}
		criterion, err := c.app.AddCriterion(name, max, weight)
		if err != nil {
			return err
		}
		fmt.Fprintf(c.out, "Критерий добавлен, ID: %d\n", criterion.ID)
	case "4":
		criteria, err := c.app.Criteria()
		if err != nil {
			return err
		}
		fmt.Fprintf(c.out, "Критериев: %d\n", len(criteria))
		for _, criterion := range criteria {
			fmt.Fprintf(c.out, "%d: %s, максимум %g, вес %g\n", criterion.ID, criterion.Name, criterion.MaxScore, criterion.Weight)
		}
	case "5":
		studentID, err := c.id("ID студента: ")
		if err != nil {
			return err
		}
		criterionID, err := c.id("ID критерия: ")
		if err != nil {
			return err
		}
		score, err := c.number("Балл: ")
		if err != nil {
			return err
		}
		if err := c.app.SetEvaluation(studentID, criterionID, score); err != nil {
			return err
		}
		fmt.Fprintln(c.out, "Оценка сохранена.")
	case "6":
		studentID, err := c.id("ID студента: ")
		if err != nil {
			return err
		}
		evaluations, err := c.app.Evaluations(studentID)
		if err != nil {
			return err
		}
		fmt.Fprintf(c.out, "Оценок: %d\n", len(evaluations))
		for _, evaluation := range evaluations {
			fmt.Fprintf(c.out, "Критерий %d: %g\n", evaluation.CriterionID(), evaluation.Score().Value())
		}
	case "7":
		results, err := c.app.Results()
		if err != nil {
			return err
		}
		if len(results) == 0 {
			fmt.Fprintln(c.out, "Студентов пока нет.")
		}
		for _, result := range results {
			fmt.Fprintf(c.out, "%d: %s — %.2f / 10\n", result.StudentID, result.Name, result.Total)
		}
	case "8":
		if err := c.app.ExportCSV("results.csv"); err != nil {
			return err
		}
		fmt.Fprintln(c.out, "Результаты сохранены в results.csv.")
	case "9":
		rule, err := c.read("1 — Пропуски равны нулю; 2 — Только выставленные оценки: ")
		if err != nil {
			return err
		}
		switch rule {
		case "1":
			c.app.SetStrategy(domain.AllCriteria{})
			fmt.Fprintln(c.out, "Пропущенные оценки считаются нулём.")
		case "2":
			c.app.SetStrategy(domain.GradedOnly{})
			fmt.Fprintln(c.out, "Учитываются только выставленные оценки.")
		default:
			return fmt.Errorf("выберите правило 1 или 2")
		}
	case "10":
		studentID, err := c.id("ID студента: ")
		if err != nil {
			return err
		}
		criterionID, err := c.id("ID критерия: ")
		if err != nil {
			return err
		}
		if err := c.app.RemoveEvaluation(studentID, criterionID); err != nil {
			return err
		}
		fmt.Fprintln(c.out, "Оценка удалена.")
	default:
		return fmt.Errorf("неизвестная команда")
	}
	return nil
}

func (c *Console) read(prompt string) (string, error) {
	fmt.Fprint(c.out, prompt)
	if !c.scanner.Scan() {
		if err := c.scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return strings.TrimSpace(c.scanner.Text()), nil
}

func (c *Console) number(prompt string) (float64, error) {
	line, err := c.read(prompt)
	if err != nil {
		return 0, err
	}
	value, err := strconv.ParseFloat(strings.ReplaceAll(line, ",", "."), 64)
	if err != nil {
		return 0, fmt.Errorf("введите число")
	}
	return value, nil
}

func (c *Console) id(prompt string) (int, error) {
	line, err := c.read(prompt)
	if err != nil {
		return 0, err
	}
	value, err := strconv.Atoi(line)
	if err != nil {
		return 0, fmt.Errorf("ID должен быть целым числом")
	}
	return value, nil
}
