package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

// TODO: Напишите свой код ниже
// Добавьте песни в соответствующие множества
// Выведите анализ рок-плейлиста (отсортируйте песни для стабильного вывода)
// Выведите анализ поп-плейлиста (отсортируйте песни для стабильного вывода)
// Создайте и выведите анализ объединённого плейлиста (отсортируйте песни для стабильного вывода)
// Выведите сводку по плейлистам
// Помните: преобразуйте ключи map в срез, отсортируйте его, затем переберите элементы, чтобы сохранить стабильный порядок

func main() {
	// Считайте строки целиком с помощью bufio.Scanner (обрабатывает названия песен с пробелами)
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	rockSongs := scanner.Text()
	scanner.Scan()
	popSongs := scanner.Text()

	// Создайте множества, используя принятый в Go приём map[string]struct{}
	rockSet := make(map[string]struct{})
	popSet := make(map[string]struct{})
	combSet := map[string]struct{}{}

	// Разберите входные строки и заполните множества
	rockList := strings.Split(rockSongs, ",")
	popList := strings.Split(popSongs, ",")

	for i := 0; i < len(rockList); i++ {
		rockSet[rockList[i]] = struct{}{}
		combSet[rockList[i]] = struct{}{}
	}

	for i := 0; i < len(popList); i++ {
		popSet[popList[i]] = struct{}{}
		combSet[popList[i]] = struct{}{}
	}


	countRock := len(rockSet)
	countPop := len(popSet)
	countCombined := len(combSet)

	sortedRock := []string{}

	for rocks := range rockSet {
		sortedRock = append(sortedRock, rocks)
	}

	sortedPop := []string{}

	for pops := range popSet {
		sortedPop = append(sortedPop, pops)
	}

	sortedComb := []string{}

	for songs := range combSet {
		sortedComb = append(sortedComb, songs)
	}

	sort.Strings(sortedRock)
	sort.Strings(sortedPop)
	sort.Strings(sortedComb)

	fmt.Printf("Rock Playlist Analysis:\n")
	fmt.Printf("Total rock songs: %d\n", countRock)
	fmt.Printf("Songs in rock playlist:\n")
	for i := 0; i < len(sortedRock); i++ {
		fmt.Printf("♪ %s\n", sortedRock[i])
	}
	fmt.Printf("Pop Playlist Analysis:\n")
	fmt.Printf("Total pop songs: %d\n", countPop)
	fmt.Printf("Songs in pop playlist:\n")
	for i := 0; i < len(sortedPop); i++ {
		fmt.Printf("♪ %s\n", sortedPop[i])
	}
	fmt.Printf("Combined Playlist Analysis:\n")
	fmt.Printf("Total unique songs: %d\n", countCombined)
	fmt.Printf("All songs in combined playlist:\n")
	for i := 0; i < len(sortedComb); i++ {
		fmt.Printf("♫ %s\n", sortedComb[i])
	}
	fmt.Printf("Playlist Summary:\n")
	fmt.Printf("Rock songs: %d\n", countRock)
	fmt.Printf("Pop songs: %d\n", countPop)
	fmt.Printf("Combined unique songs: %d\n", countCombined)
}
