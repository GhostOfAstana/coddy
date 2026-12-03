package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// TODO: Напишите свой код ниже
// Обработайте каждый навык, используя range для перебора ВСЕХ навыков в срезе
// Используйте идиому comma ok: _, exists := skillSet[skill]
// Добавляйте новые навыки с помощью: skillSet[skill] = struct{}{}
// Выведите результаты обработки каждого навыка
// Вычислите и выведите сводку прогресса с помощью len(skills)
// Выведите все навыки из полного набора навыков (для единообразия вывода можно использовать сортировку)

func main() {
	// Считайте входные данные
	var countStr string
	var skillsStr string
	fmt.Scanln(&countStr)
	fmt.Scanln(&skillsStr)
	
	// Преобразуйте строку с количеством в целое число (только для справки — в цикле не используется)
	_, err := strconv.Atoi(countStr) 
	if err != nil {
		fmt.Printf("Unavailable value %v\n", err)
		return
	}

	// Инициализируйте набор навыков начальными навыками
	skillSet := map[string]struct{}{
		"Programming":     struct{}{},
		"Problem Solving": struct{}{},
		"Communication":   struct{}{},
	}
	
	// Разделите строку навыков на отдельные навыки
	skills := strings.Split(skillsStr, ",")
	newSkill := 0
	for _, skill := range skills {
		_, exists := skillSet[skill]
		if exists {
			fmt.Printf("Already mastered: %s\n", skill)
		} else {
			fmt.Printf("Learning new skill: %s\n", skill)
			skillSet[skill] = struct{}{}
			newSkill++
		}
	}
	fmt.Printf("Skills processed: %d\n", len(skills))
	fmt.Printf("New skills learned: %d\n", newSkill)
	fmt.Printf("Total skills mastered: %d\n", len(skillSet))
	completeSkills := []string{}
	for skill := range skillSet {
		completeSkills = append(completeSkills, skill)
	}
	sort.Strings(completeSkills)
	fmt.Printf("Complete skill set:\n")
	for i := 0; i < len(completeSkills); i++ {
		fmt.Printf("✓ %s\n", completeSkills[i])
	}
}
