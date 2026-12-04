package main

import (
	"fmt"
	"strings"
)
// TODO: Напишите свой код ниже
// Создайте множество с помощью map[string]struct{}
// Добавьте членов команды в множество
// Проверьте каждого человека с помощью идиомы comma ok
// Выведите результаты проверки и сводку

func main() {
	// Считайте входные данные
	var teamMembersInput string
	var peopleToCheckInput string
	fmt.Scanln(&teamMembersInput)
	fmt.Scanln(&peopleToCheckInput)
	
	// Разберите входные строки
	teamMembers := strings.Split(teamMembersInput, ",")
	peopleToCheck := strings.Split(peopleToCheckInput, ",")
	
	mnojestvo := map[string]struct{}{}

	for i := 0; i < len(teamMembers); i++ {
		mnojestvo[teamMembers[i]] = struct{}{}
	}
	team := 0
	nonTeam := 0
	for i := 0; i < len(peopleToCheck); i++ {
		_, exists := mnojestvo[peopleToCheck[i]]
		if exists {
			fmt.Printf("%s is on the team\n", peopleToCheck[i])
			team++
		} else {
			fmt.Printf("%s is not on the team\n", peopleToCheck[i])
			nonTeam++
		}
	}
	fmt.Printf("Team size: %d\n", len(mnojestvo))
	fmt.Printf("People checked: %d\n", len(peopleToCheck))
	fmt.Printf("Team members found: %d\n", team)
	fmt.Printf("Non-team members: %d\n", nonTeam)
}
