package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func main() {
	// Считайте входные данные
	var countStr string
	var languagesStr string
	fmt.Scanln(&countStr)
	fmt.Scanln(&languagesStr)
	
	// Преобразуйте строку count в целое число (для этого задания не требуется)
	count, err := strconv.Atoi(countStr)
	if err != nil {
		fmt.Printf("Unavaliable value: %v\n", err)
		return
	}
	
	// Разделите строку languages по запятым
	languages := strings.Split(languagesStr, ",")
	if count != len(languages) {
		fmt.Printf("Language count mismatch\n")
		return
	}
	
	// Создайте множество, используя идиому map[string]struct{}
	languageSet := map[string]struct{}{}
	
	// TODO: Напишите свой код ниже
	// Обработайте каждый язык и проверьте, есть ли он во множестве
	// Используйте идиому comma ok: _, exists := languageSet[language]
	// Выведите "Added: [language]" или "Already exists: [language]"
	// Добавьте языки во множество, используя литерал пустой структуры {}
	totalCount := 0
	unique := 0
	for i := 0; i < len(languages); i++ {
		_, exists := languageSet[languages[i]]
		if exists {
			fmt.Printf("Already exists: %s\n", languages[i])
		} else {
			languageSet[languages[i]] = struct{}{}
			fmt.Printf("Added: %s\n", languages[i])	
			unique++
		}
		totalCount++
	}
	fmt.Printf("Total languages processed: %d\n", totalCount)
	fmt.Printf("Unique languages: %d\n", unique)


	// Выведите сводную информацию
	// Выведите общее число обработанных языков и число уникальных языков
	
	// Выведите все уникальные языки из множества
	fmt.Println("Programming languages in set:")
	uniqueLanguages := []string{}
	for language := range languageSet {
		uniqueLanguages = append(uniqueLanguages, language)
	}
	// Преобразуйте map в срез и отсортируйте его для стабильного вывода
	// Выведите каждый язык в формате "- [language]"
	sort.Strings(uniqueLanguages)
	for i := 0; i < len(uniqueLanguages); i++ {
		fmt.Printf("- %s\n", uniqueLanguages[i])
	}
}
