// ========== Go Advanced Functions Methods ==========

// func functionName()          - Объявление обычной функции
// func functionName() type     - Функция с возвращаемым значением типа type
// func functionName(param1 type, param2 type) type - Функция с параметрами и возвращаемым значением
// func() {...}                 - Анонимная функция
// return                       - Возврат значения из функции
// defer functionName()         - Ожидание выполнения функции после завершения текущей
// closure                      - Замыкания (функции, которые захватывают переменные из внешней области видимости)
// variadic functions           - Функции с переменным числом аргументов
// function as argument         - Передача функции как аргумента другой функции
// function that returns a function - Функция, возвращающая другую функцию

// ========== Пример использования ==========

package main

import "fmt"

// 1. Обычная функция, принимающая параметры и возвращающая значение
func add(a, b int) int {
    return a + b
}

// 2. Анонимная функция
func main() {
    // Вызов обычной функции
    result := add(3, 4)
    fmt.Println("Result of add:", result)

    // 3. Анонимная функция
    multiply := func(a, b int) int {
        return a * b
    }
    fmt.Println("Result of multiply:", multiply(4, 5))

    // 4. Замыкание (Closure)
    closure := func(a int) func() int {
        return func() int {
            return a * a // Замыкание захватывает переменную 'a'
        }
    }

    closureFunc := closure(3)
    fmt.Println("Closure result:", closureFunc()) // 9

    // 5. Функция с переменным числом аргументов
    sum := func(nums ...int) int {
        total := 0
        for _, num := range nums {
            total += num
        }
        return total
    }

    fmt.Println("Sum of numbers:", sum(1, 2, 3, 4, 5)) // 15

    // 6. defer для отложенного выполнения
    fmt.Println("Before defer")
    defer fmt.Println("This will be printed last.") // Эта строка будет выведена после завершения функции main
    fmt.Println("After defer")

    // 7. Функция как аргумент
    applyFunc := func(x int, f func(int) int) int {
        return f(x)
    }

    double := func(n int) int {
        return n * 2
    }

    result = applyFunc(5, double) // Применяем функцию 'double' к 5
    fmt.Println("Result of applyFunc with double:", result)

    // 8. Функция, возвращающая другую функцию
    outer := func() func() int {
        count := 0
        return func() int {
            count++
            return count
        }
    }

    counter := outer() // Получаем функцию-счётчик
    fmt.Println("Counter:", counter()) // 1
    fmt.Println("Counter:", counter()) // 2
    fmt.Println("Counter:", counter()) // 3
}
