// ========== Go Functions Methods ==========

// func functionName()           - Объявление функции без параметров и возвращаемых значений
// func functionName(param1 type, param2 type) - Объявление функции с параметрами
// return value                 - Возврат значения из функции
// func functionName() (type1, type2) - Объявление функции с несколькими возвращаемыми значениями
// named return values          - Именованные возвращаемые значения
// defer functionName()         - Ожидание выполнения функции после завершения текущей функции
// functionName := func() {...} - Присваивание функции переменной (функция как переменная)
// closure                      - Замыкания (функции, которые захватывают переменные из внешней области видимости)

// ========== Пример использования ==========

package main

import "fmt"

// Функция без параметров и возвращаемого значения
func greet() {
    fmt.Println("Hello, Go!")
}

// Функция с параметрами и возвращаемым значением
func add(a, b int) int {
    return a + b
}

// Функция с несколькими возвращаемыми значениями
func swap(x, y int) (int, int) {
    return y, x
}

// Функция с именованными возвращаемыми значениями
func calculate(a, b int) (sum int, difference int) {
    sum = a + b
    difference = a - b
    return // возвращаемые значения будут автоматически возвращены
}

// Использование defer для отложенного вызова
func delayedMessage() {
    defer fmt.Println("This will be printed last.")
    fmt.Println("This will be printed first.")
}

// Функция как переменная (функции могут быть присвоены переменным)
func main() {
    greet() // Вызов функции без параметров

    // Вызов функции с параметрами и возврат значения
    result := add(3, 5)
    fmt.Println("Result of add:", result)

    // Вызов функции, которая возвращает несколько значений
    a, b := swap(1, 2)
    fmt.Println("Swapped values:", a, b)

    // Использование функции с именованными возвращаемыми значениями
    sum, diff := calculate(10, 3)
    fmt.Println("Sum:", sum, "Difference:", diff)

    // Демонстрация defer
    delayedMessage()

    // Функция как переменная
    multiply := func(a, b int) int {
        return a * b
    }
    fmt.Println("Multiplication result:", multiply(4, 6))

    // Замыкания (Closure)
    closureExample := func(x int) func() int {
        return func() int {
            return x * x
        }
    }
    closureResult := closureExample(5)
    fmt.Println("Closure result:", closureResult())
}
