package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

// TODO: Напишите свой код ниже
// 1. Создайте множество с помощью map[string]struct{} для хранения художественных книг
// 2. Добавьте каждую книгу из fictionList в множество
// 3. Обработайте каждую книгу из removeList и проверьте, есть ли она в множестве
// 4. Отобразите процесс удаления и используйте функцию delete()
// 5. Выведите итоговую статистику
// 6. Выведите список книг, оставшихся в коллекции
// Не забудьте отсортировать оставшиеся книги для единообразного вывода

func main() {
	// Считывайте ввод с помощью Scanner, чтобы поддерживать названия книг с пробелами
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	fictionBooks := scanner.Text()
	scanner.Scan()
	booksToRemove := scanner.Text()

	// Разберите входные строки
	fictionList := strings.Split(fictionBooks, ",")
	removeList := strings.Split(booksToRemove, ",")

	books := map[string]struct{}{}
	collection := 0
	removed := 0
	for i := 0; i < len(fictionList); i++ {
		books[fictionList[i]] = struct{}{}
	}
	collection = len(books)
	notFounded := 0
	for i := 0; i < len(removeList); i++ {
		_, exists := books[removeList[i]]
		if exists {
			fmt.Printf("Removing: %s\n", removeList[i])
			delete(books, removeList[i])
			removed++
		} else {
			fmt.Printf("Not found: %s\n",removeList[i])
			notFounded++
		}
	}
	fmt.Printf("Initial collection size: %d\n", collection)
	fmt.Printf("Removal requests: %d\n", len(removeList))
	fmt.Printf("Books successfully removed: %d\n", removed)
	fmt.Printf("Books not found: %d\n", notFounded)
	fmt.Printf("Final collection size: %d\n", len(books))
	remainingBooks := []string{}
	for book := range books {
		remainingBooks = append(remainingBooks, book)
	}
	sort.Strings(remainingBooks)
	fmt.Printf("Remaining books in fiction collection:\n", )
	if len(remainingBooks) == 0 {
		fmt.Printf("- Collection is empty\n")
	} else {
		for remain := range remainingBooks {
			fmt.Printf("- %s\n", remainingBooks[remain])
		}
	}
}
