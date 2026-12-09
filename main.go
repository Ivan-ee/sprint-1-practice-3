package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

var (
	ErrEmptyCompany  = errors.New("компания пустая")
	ErrInvalidSalary = errors.New("зарплата должна быть положительным числом")
	ErrUnknownGrade  = errors.New("неизвестный грейд")
)

type Vacancy struct {
	Company string `json:"company"`
	Grade   string `json:"grade"`
	Salary  int    `json:"salary"`
}

func NewVacancy(company, grade string, salary int) (*Vacancy, error) {

	company = strings.TrimSpace(company)
	grade = strings.ToLower(strings.TrimSpace(grade))

	if company == "" {
		return nil, &FieldError{
			Field: "company",
			Err:   ErrEmptyCompany,
		}
	}

	if grade != "junior" &&
		grade != "middle" &&
		grade != "senior" &&
		grade != "lead" {
		return nil, &FieldError{
			Field: "grade",
			Err:   ErrUnknownGrade,
		}
	}

	if salary <= 0 {
		return nil, &FieldError{
			Field: "salary",
			Err:   ErrInvalidSalary,
		}
	}

	vacancy := Vacancy{
		Company: company,
		Grade:   grade,
		Salary:  salary,
	}

	return &vacancy, nil
}

type FieldError struct {
	Field string
	Err   error
}

func (e *FieldError) Error() string {
	return fmt.Sprintf("%s: %v", e.Field, e.Err)
}

func (e *FieldError) Unwrap() error {
	return e.Err
}

func main() {
	vacancies, err := loadVacancies()
	if err != nil {
		fmt.Println("Ошибка загрузки:", err)
		return
	}

	fmt.Println("Трекер вакансий запущен!")
	fmt.Println("Команды: add, list, top, exit")

	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		parts := strings.Fields(scanner.Text())

		if len(parts) == 0 {
			continue
		}

		switch parts[0] {
		case "exit":
			fmt.Println("До свидания!")
			return

		case "add":
			if len(parts) != 4 {
				fmt.Println("Использование: add <компания> <грейд> <зарплата>")
				continue
			}

			company := parts[1]

			grade := parts[2]

			salary, err := strconv.Atoi(parts[3])
			if err != nil {
				fmt.Println("Зарплата должна быть числом")
				continue
			}

			vacancy, err := NewVacancy(company, grade, salary)
			if err != nil {
				fmt.Printf("не удалось создать вакансию: %v\n", err)
				continue
			}

			updated, err := addVacancy(vacancies, vacancy)
			if err != nil {
				fmt.Println("Ошибка сохранения:", err)
				continue
			}

			vacancies = updated

			fmt.Println("Вакансия успешно добавлена!")

		case "list":
			if len(vacancies) == 0 {
				fmt.Println("Вакансий пока нет")
				continue
			}

			for i, vacancy := range vacancies {
				fmt.Printf(
					"Вакансия #%d | Компания: %s | Грейд: %s | Зарплата: %d\n",
					i+1,
					vacancy.Company,
					vacancy.Grade,
					vacancy.Salary,
				)
			}

		case "top":

			if len(parts) != 2 {
				fmt.Println("Использование: top <N>")
				continue
			}

			n, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Println("Количество должно быть числом")
				continue
			}

			if n <= 0 {
				fmt.Println("Количество должно быть положительным")
				continue
			}

			if len(vacancies) == 0 {
				fmt.Println("Вакансий пока нет")
				continue
			}

			sortedVacancies := make([]Vacancy, len(vacancies))
			copy(sortedVacancies, vacancies)

			sort.SliceStable(sortedVacancies, func(i, j int) bool {
				return sortedVacancies[i].Salary > sortedVacancies[j].Salary
			})

			if n > len(sortedVacancies) {
				n = len(sortedVacancies)
			}

			for i := 0; i < n; i++ {
				v := sortedVacancies[i]

				fmt.Printf(
					"Вакансия #%d | Компания: %s | Грейд: %s | Зарплата: %d\n",
					i+1,
					v.Company,
					v.Grade,
					v.Salary,
				)
			}

		default:
			fmt.Println("Не знаю такую команду")
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Ошибка чтения:", err)
	}
}

func loadVacancies() ([]Vacancy, error) {

	data, err := os.ReadFile("vacancies.json")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Vacancy{}, nil
		}

		return nil, fmt.Errorf("не удалось прочитать vacancies.json: %w", err)
	}

	var vacancies []Vacancy

	if err := json.Unmarshal(data, &vacancies); err != nil {
		return nil, fmt.Errorf("не удалось разобрать JSON: %w", err)
	}

	return vacancies, nil
}

func addVacancy(vacancies []Vacancy, vacancy *Vacancy) ([]Vacancy, error) {
	updated := make([]Vacancy, len(vacancies), len(vacancies)+1)
	copy(updated, vacancies)

	updated = append(updated, *vacancy)

	if err := saveToFileVacancies(updated); err != nil {
		return vacancies, fmt.Errorf("не удалось записать в файл: %w", err)
	}

	return updated, nil
}

func saveToFileVacancies(vacancies []Vacancy) error {

	data, err := json.MarshalIndent(vacancies, "", "  ")
	if err != nil {
		return fmt.Errorf("ошибка создания JSON: %w", err)
	}

	if err := os.WriteFile("vacancies.json", data, 0644); err != nil {
		return fmt.Errorf("ошибка записи файла: %w", err)
	}

	return nil
}
