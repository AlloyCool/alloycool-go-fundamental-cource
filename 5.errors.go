// ========== Go Errors Methods ==========

// errors.New("message")               - Создание нового объекта ошибки с заданным сообщением
// fmt.Errorf("format", ...)            - Форматирование ошибки с помощью fmt
// error interface                      - Интерфейс ошибки, который должен реализовывать тип ошибки
// err != nil                           - Проверка на наличие ошибки (не nil)
// panic(err)                           - Генерация паники с ошибкой
// recover()                            - Восстановление от паники (отлов ошибки)
// custom error type                    - Создание кастомных типов ошибок
// fmt.Println(err)                     - Вывод ошибки в консоль

// ========== Пример использования ==========

package main

import (
    "fmt"
    "errors"
)

// Функция, которая может возвращать ошибку
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("division by zero") // Создание ошибки с сообщением
    }
    return a / b, nil
}

// Функция, которая использует fmt.Errorf для создания форматированной ошибки
func readFile(fileName string) error {
    if fileName == "" {
        return fmt.Errorf("invalid file name: %s", fileName) // Форматирование ошибки с сообщением
    }
    return nil
}

// Пример кастомной ошибки с определением типа
type FileError struct {
    FileName string
    Err      error
}

func (e *FileError) Error() string {
    return fmt.Sprintf("file error with %s: %v", e.FileName, e.Err)
}

// Пример отлова ошибок с помощью panic и recover
func processWithPanic() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("Recovered from panic:", r) // Отлов паники
        }
    }()
    panic(errors.New("something went wrong")) // Генерация паники
}

// Пример использования ошибок и обработки их
func main() {
    // Пример деления с ошибкой
    result, err := divide(10, 0)
    if err != nil {
        fmt.Println("Error:", err) // Обработка ошибки
    } else {
        fmt.Println("Result:", result)
    }

    // Пример с fmt.Errorf
    err = readFile("")
    if err != nil {
        fmt.Println("Error:", err) // Обработка ошибки
    }

    // Пример с кастомной ошибкой
    fileErr := &FileError{
        FileName: "example.txt",
        Err:      errors.New("file not found"),
    }
    fmt.Println("Custom Error:", fileErr)

    // Пример успешного выполнения
    err = readFile("file.txt")
    if err != nil {
        fmt.Println("Error:", err)
    } else {
        fmt.Println("File read successfully.")
    }

    // Пример паники и её отлова
    processWithPanic()
}
