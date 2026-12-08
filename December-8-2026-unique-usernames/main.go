package main

import (
	"fmt"
	"sort"
	"strings"
)
	// TODO: Напишите код ниже
	// 1. Добавьте существующие имена пользователей в множество
	// 2. Обработайте каждую попытку регистрации
	// 3. Выведите результат каждой попытки регистрации
	// 4. Подсчитайте и выведите сводку
	// 5. Выведите список всех зарегистрированных имён пользователей (не забудьте отсортировать их для единообразного вывода)

func main() {
	// Считайте входные данные
	var existingUsernames string
	var newRegistrations string
	fmt.Scanln(&existingUsernames)
	fmt.Scanln(&newRegistrations)
	
	// Разберите входные строки
	existing := strings.Split(existingUsernames, ",")
	attempts := strings.Split(newRegistrations, ",")
	
	// Создайте множество идиоматичным для Go способом
	userSet := map[string]struct{}{}
    tryCount := len(attempts)
    success := 0
    rejected := 0
	for i := 0; i < len(existing); i++ {
        userSet[existing[i]] = struct{}{}
    }
	initial := len(userSet)
    for i := 0; i < len(attempts); i++ {
        _, exists := userSet[attempts[i]]
        if exists {
            fmt.Printf("Username taken: %s\n", attempts[i])
            rejected++
        } else {
            fmt.Printf("Registered: %s\n", attempts[i])
            userSet[attempts[i]] = struct{}{}
            success++
        }
    }
    fmt.Printf("Registration Summary:\n")
    fmt.Printf("Initial usernames: %d\n", initial)
    fmt.Printf("Registration attempts: %d\n", tryCount)
    fmt.Printf("Successful registrations: %d\n", success)
    fmt.Printf("Rejected (duplicate): %d\n", rejected)
    fmt.Printf("Total registered usernames: %d\n", len(userSet))
    fmt.Printf("All registered usernames:\n")
    sorted := []string{}
    for registered := range userSet {
        sorted = append(sorted, registered)   
    }
    sort.Strings(sorted)
    for nicknames := range sorted {
        fmt.Printf("@%s\n", sorted[nicknames])
    }
}
