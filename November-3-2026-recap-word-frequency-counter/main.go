package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	// Прочитать полную строку текста (включая пробелы)
	scanner.Scan()
	text := scanner.Text()

	// Прочитать значение порога
	scanner.Scan()
	thresholdStr := scanner.Text()

	// Преобразовать threshold в целое число
	threshold, err := strconv.Atoi(thresholdStr)
    if err != nil {
        fmt.Printf("Invalid value: %v\n", err)
        return
    }

	// TODO: Напишите ваш код ниже
	// 1. Создайте функцию countWords, которая возвращает map[string]int
	//    Подсказка: используйте strings.Fields и strings.ToLower для разделения и нормализации слов
	// 2. Use the function to count word frequencies
	// 3. Отфильтруйте слова, которые появляются как минимум 'threshold' раз
	// 4. Отсортируйте отфильтрованные слова по алфавиту и отобразите их
	// 5. Вычислите и отобразите сводную статистику

    func countWords(s string) map[string]int {
        words := map[string]int{}
        wordsDiv := strings.Fields(s)
        for i := 0; i < len(wordsDiv); i++ {
            current := strings.ToLower(wordsDiv[i])
            words[current]++
        }
        return words
    }

	_ = text
	_ = threshold
	fmt.Println("Word Frequency Analysis:")
}
