package main

import (
	"errors"
	"fmt"
	"strings"
)
// TODO: Напишите свой код ниже
// 1. Определите три сигнальные ошибки с помощью errors.New()
// 2. Создайте исходную ошибку в зависимости от типа ошибки
// 3. Создайте обёрнутую ошибку уровня базы данных с помощью fmt.Errorf и %w
// 4. Создайте обёрнутую ошибку уровня сервиса
// 5. Используйте errors.Is для проверки каждой сигнальной ошибки
// 6. Выведите результаты и цепочку ошибок
var (
    ErrConnectionTimeout = errors.New("connection timeout")
    ErrConnectionRefused = errors.New("connection refused")
    ErrDatabaseNotFound  = errors.New("database not found")
)

func main() {
	// Считайте входные данные
	var dbOperation string
	var appContext string
	fmt.Scanln(&dbOperation)
	fmt.Scanln(&appContext)
	
	// Разберите входные данные
	dbParts := strings.Split(dbOperation, ",")
	databaseName := dbParts[0]
	operation := dbParts[1]
	errorType := dbParts[2]
	
	contextParts := strings.Split(appContext, ",")
	serviceName := contextParts[0]
	retryCount := contextParts[1]
	
	var originalError error

	switch errorType {
	case "connection_timeout":
		originalError = ErrConnectionTimeout
	case "connection_refused":
		originalError = ErrConnectionRefused
	case "database_not_found":
		originalError = ErrDatabaseNotFound
	default:
		originalError = errors.New("unknown database error")
	}

	dbErr := fmt.Errorf("failed to %s database %s: %w", operation, databaseName, originalError)
	serviceErr := fmt.Errorf("%s database operation failed after %s retries: %w", serviceName, retryCount, dbErr)

	fmt.Printf("Checking for connection timeout: %t\n", errors.Is(serviceErr, ErrConnectionTimeout))
	fmt.Printf("Checking for connection refused: %t\n", errors.Is(serviceErr, ErrConnectionRefused))
	fmt.Printf("Checking for database not found: %t\n", errors.Is(serviceErr, ErrDatabaseNotFound))

	fmt.Printf("Error Chain:\n")
	fmt.Printf("Original: %v\n", originalError)
	fmt.Printf("Database level: %v\n", dbErr)
	fmt.Printf("Service level: %v\n", serviceErr)

	var detectedErrorType string

	if errors.Is(serviceErr, ErrConnectionTimeout) {
	    detectedErrorType = "Connection Timeout"
	} else if errors.Is(serviceErr, ErrConnectionRefused) {
	    detectedErrorType = "Connection Refused"
	} else if errors.Is(serviceErr, ErrDatabaseNotFound) {
	    detectedErrorType = "Database Not Found"
	} else {
	    detectedErrorType = "Unknown Error"
	}

	fmt.Printf("Error Analysis:\n")
	fmt.Printf("Database: %s\n", databaseName)
	fmt.Printf("Operation: %s\n", operation)
	fmt.Printf("Service: %s\n", serviceName)
	fmt.Printf("Retries: %s\n", retryCount)
	fmt.Printf("Error type detected: %v\n", detectedErrorType)
}
