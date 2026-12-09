package main

import (
	"fmt"
	"strconv"
	"strings"
)
	// TODO: Напишите свой код ниже
	// 1. Создайте структуру ValidationError с полями Field и Message
	// 2. Реализуйте метод Error() для ValidationError
	// 3. Создайте функцию validateUser, которая возвращает ValidationError, если валидация не пройдена
	// 4. Вызовите функцию validateUser и обработайте результат
type ValidationError struct {
	Field string
	Message string
}

func (err ValidationError) Error() string {
	return fmt.Sprintf("Validation failed for %s: %s", err.Field, err.Message)
}

func validateUser(username string, email string, age int, length int, maxAge int) error {
	if len(username) < length {
		return ValidationError {
			Field: "username",
			Message: "too short",
		}
	}
	if !strings.Contains(email, "@") {
    	return ValidationError {
        	Field: "email",
        	Message: "must contain @ symbol",
    	}
	}
	if age < 18 || age > maxAge {
		return ValidationError {
        Field: "age",
        Message: "must be between 18 and maximum age",
    	}
	}
	return nil
}

func main() {
	// Считайте входные данные
	var userData string
	var validationRules string
	fmt.Scanln(&userData)
	fmt.Scanln(&validationRules)
	
	// Разберите данные пользователя
	userParts := strings.Split(userData, ",")
	username := userParts[0]
	email := userParts[1]
	ageStr := userParts[2]
	
	// Разберите правила валидации
	ruleParts := strings.Split(validationRules, ",")
	minUsernameLength, err := strconv.Atoi(ruleParts[0])
	if err != nil {
		fmt.Printf("Unavailavble value: %v\n", err)
		return
	}
	maxAge, err := strconv.Atoi(ruleParts[1])
	if err != nil {
		fmt.Printf("Unavailavble value: %v\n", err)
		return
	}
	
	// Преобразуйте возраст в целое число
	age, err := strconv.Atoi(ageStr)
	if err != nil {
		fmt.Printf("Unavailavble value: %v\n", err)
		return
	}
	// Выведите результат валидации и сводку
	// Сначала выведите результат валидации, затем сводку
	var status string
	err = validateUser(username, email, age, minUsernameLength, maxAge)
	if err != nil {
		fmt.Printf("%v\n", err.Error())
		status = "FAILED"
	} else {
		fmt.Printf("User validation successful\n")
		status = "PASSED"
	}
	fmt.Printf("Validation Summary:\n")
	fmt.Printf("Username: %s\n", username)
	fmt.Printf("Email: %s\n", email)
	fmt.Printf("Age: %d\n", age)
	fmt.Printf("Status: %s\n", status)
}
