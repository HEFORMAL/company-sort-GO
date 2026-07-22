package main

import (
	"fmt"
	"sort"
)

type CompanyInterface interface {
	AddWorkerInfo(name, position string, salary, experience uint) error
	SortWorkers() ([]string, error)
}
type Worker struct {
	name       string
	position   string
	salary     uint
	experience uint
}
type Company struct {
	workers []Worker
}

func (c *Company) AddWorkerInfo(name, position string, salary, experience uint) error {
	newWorker := Worker{
		name:       name,
		position:   position,
		salary:     salary,
		experience: experience,
	}

	c.workers = append(c.workers, newWorker)
	return nil
}

func (c *Company) SortWorkers() ([]string, error) {
	positionRank := map[string]int{
		"директор":       5,
		"зам. директора": 4,
		"начальник цеха": 3,
		"мастер":         2,
		"рабочий":        1,
	}

	sort.Slice(c.workers, func(i, j int) bool {

		incomeI := c.workers[i].salary * c.workers[i].experience
		incomeJ := c.workers[j].salary * c.workers[j].experience

		if incomeI != incomeJ {
			return incomeI > incomeJ
		}
		return positionRank[c.workers[i].position] > positionRank[c.workers[j].position]
	})

	result := []string{}
	for _, w := range c.workers {
		income := w.salary * w.experience
		result = append(result, fmt.Sprintf("%s — %d — %s", w.name, income, w.position))
	}

	return result, nil
}


func main() {
	var company CompanyInterface = &Company{}
	company.AddWorkerInfo("Михаил", "директор", 1000, 12)       
	company.AddWorkerInfo("Андрей", "мастер", 590, 20)           
	company.AddWorkerInfo("Игорь", "зам. директора", 1100, 10)  
	company.AddWorkerInfo("Олег", "рабочий", 500, 25)         
	sortedList, err := company.SortWorkers()
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	fmt.Println("Отсортированный список сотрудников:")
	for _, info := range sortedList {
		fmt.Println(info)
	}
}