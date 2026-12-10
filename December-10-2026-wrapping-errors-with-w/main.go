package main

import (
	"errors"
	"fmt"
	"strings"
)

// TODO: Напишите свой код ниже
// Создать исходную ошибку на основе status
// Создать обёрнутую ошибку на уровне файла
// Создать обёрнутую ошибку на уровне компонента
// Создать обёрнутую ошибку на уровне сервиса
// Вывести ошибку на каждом уровне и сводку

func main() {
	// Считать входные данные
	var fileDetails string
	var systemContext string
	fmt.Scanln(&fileDetails)
	fmt.Scanln(&systemContext)
	
	// Разобрать входные данные
	fileInfo := strings.Split(fileDetails, ",")
	filename := fileInfo[0]
	operation := fileInfo[1]
	status := fileInfo[2]
	
	contextInfo := strings.Split(systemContext, ",")
	serviceName := contextInfo[0]
	component := contextInfo[1]

	var originalErr error
	
	switch status {
	case "permission_denied":
		originalErr = errors.New("permission denied")
	case "not_found":
		originalErr = errors.New("file not found")
	case "corrupted":
		originalErr = errors.New("file corrupted")
	default:
		originalErr = errors.New("unknown error")
	}

	fileErr := fmt.Errorf("failed to %s file %s: %w", operation, filename, originalErr)
	componentErr := fmt.Errorf("%s error: %w", component, fileErr)
	serviceErr := fmt.Errorf("%s operation failed: %w", serviceName, componentErr)

	fmt.Printf("Original error: %v\n", originalErr)
	fmt.Printf("File level: %v\n", fileErr)
	fmt.Printf("Component level: %v\n", componentErr)
	fmt.Printf("Service level: %v\n", serviceErr)

	fmt.Printf("Error Chain Summary:\n")
	fmt.Printf("File: %s\n", filename)
	fmt.Printf("Operation: %s\n", operation)
	fmt.Printf("Component: %s\n", component)
	fmt.Printf("Service: %s\n", serviceName)
	fmt.Printf("Root cause: %v\n", originalErr)
}
