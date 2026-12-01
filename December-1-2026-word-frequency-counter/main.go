package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
    "strings"
    "sort"
)

// TODO: Напишите свой код ниже
// 1. Создайте функцию countWords, которая возвращает map[string]int
//    Подсказка: используйте strings.Fields и strings.ToLower для разделения слов и приведения их к единому регистру
// 2. Используйте функцию для подсчёта частоты слов
// 3. Отберите слова, которые встречаются не менее 'threshold' раз
// 4. Отсортируйте отобранные слова по алфавиту и выведите их
// 5. Вычислите и выведите сводную статистику

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	// Считайте всю строку текста (включая пробелы)
	scanner.Scan()
	text := scanner.Text()

	// Считайте пороговое значение
	scanner.Scan()
	thresholdStr := scanner.Text()

	// Преобразуйте threshold в целое число
	threshold, err := strconv.Atoi(thresholdStr)
    if err != nil {
        fmt.Printf("Unavailable value: %v", err)
        return
    }

	prepared := countWords(text)
    repeated := 0
    suitable := []string{}
    maxWord := ""
    maxCount := 0
    for word, count := range prepared {
        if count >= threshold {
            repeated++
            suitable = append(suitable, word)
        }
        if count > maxCount || (count == maxCount && word < maxWord) {
            maxCount = count
            maxWord = word
        }
    }

    sort.Strings(suitable)

	fmt.Println("Word Frequency Analysis:")

    for i := 0; i < len(suitable); i++ {
        word := suitable[i]
        count := prepared[word]
        fmt.Printf("%s: %d\n", word, count)
    }

    fmt.Printf("Total unique words: %d\n", len(prepared))
    fmt.Printf("Words above threshold: %d\n", repeated)
    fmt.Printf("Most frequent word: %s (%d times)\n", maxWord, maxCount)
}

func countWords(s string) map[string]int {
    words := strings.Fields(s)
    frequency := map[string]int{}
    for i := 0; i < len(words); i++ {
        lowerWords := strings.ToLower(words[i])
        frequency[lowerWords]++
    }
    return frequency
}
