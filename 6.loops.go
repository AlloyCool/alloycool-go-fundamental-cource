// ========== Go Loops Methods ==========

// for                                - Основной цикл в Go, который работает как while или do-while
// for initialization; condition; post - Обычный цикл с инициализацией, условием и шагом
// for range                          - Цикл по коллекциям (массивы, срезы, строки, карты и каналы)
// break                               - Прерывание выполнения цикла
// continue                            - Переход к следующей итерации цикла
// labeled break/continue              - Метки для управления вложенными циклами
// go                                  - Запуск горутины (асинхронный цикл)

// ========== Пример использования ==========

package main

import "fmt"

func main() {
    // ========== Обычный цикл for ==========

    // Базовый цикл с инициализацией, условием и шагом
    fmt.Println("Basic for loop:")
    for i := 0; i < 5; i++ {
        fmt.Println(i)
    }

    // ========== Цикл for с условием ==========

    // Цикл с условием, аналогичный while
    fmt.Println("\nWhile-like loop:")
    j := 0
    for j < 5 {
        fmt.Println(j)
        j++
    }

    // ========== Цикл for с метками ==========

    // Вложенные циклы с метками для break и continue
    fmt.Println("\nLabeled break and continue:")
    outerLoop:
    for i := 0; i < 3; i++ {
        for j := 0; j < 3; j++ {
            if j == 2 {
                fmt.Println("Breaking outer loop")
                break outerLoop // Прерывание внешнего цикла
            }
            fmt.Println("i:", i, "j:", j)
        }
    }

    // ========== Цикл for range ==========

    // Цикл range для перебора коллекций (срезов, массивов, строк и карт)
    fmt.Println("\nFor range loop (array):")
    arr := [3]int{1, 2, 3}
    for index, value := range arr {
        fmt.Printf("Index %d: Value %d\n", index, value)
    }

    // Цикл range для перебора строки (индексы и символы)
    fmt.Println("\nFor range loop (string):")
    str := "Go"
    for index, char := range str {
        fmt.Printf("Index %d: Character %c\n", index, char)
    }

    // Цикл range для карты
    fmt.Println("\nFor range loop (map):")
    m := map[string]int{"a": 1, "b": 2, "c": 3}
    for key, value := range m {
        fmt.Printf("Key: %s, Value: %d\n", key, value)
    }

    // Цикл range для канала (для горутин)
    ch := make(chan int, 3)
    go func() {
        for i := 0; i < 3; i++ {
            ch <- i
        }
        close(ch) // Закрытие канала
    }()
    fmt.Println("\nFor range loop (channel):")
    for val := range ch {
        fmt.Println(val)
    }

    // ========== Цикл с break и continue ==========

    fmt.Println("\nBreak and Continue example:")

    // Пример с break (выход из цикла)
    for i := 0; i < 5; i++ {
        if i == 3 {
            fmt.Println("Breaking loop at i =", i)
            break
        }
        fmt.Println(i)
    }

    // Пример с continue (пропуск текущей итерации)
    for i := 0; i < 5; i++ {
        if i == 3 {
            fmt.Println("Skipping iteration at i =", i)
            continue
        }
        fmt.Println(i)
    }
    
    // ========== Цикл с горутиной (go) ==========

    fmt.Println("\nStarting Goroutines:")

    // Запуск асинхронных горутин
    for i := 0; i < 5; i++ {
        go func(i int) {
            fmt.Println("Goroutine:", i)
        }(i)
    }

    // Пауза, чтобы горутины успели завершиться
    fmt.Println("Waiting for goroutines to complete...")
    fmt.Scanln()
}
