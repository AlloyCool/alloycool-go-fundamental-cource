// ========== Go Variable Methods ==========

// var variableName type      -     Объявление переменной с указанием типа
// := variableName = value    -     Краткая форма объявления переменной (аналог var)
// zeroValue(variableName)     -    Значение переменной по умолчанию (нулевое значение)
// const variableName = value  -    Объявление константы
// variableName = value       -     Присваивание нового значения переменной
// &variableName              -     Получение адреса переменной (указатель)
// *pointer                   -     Разыменование указателя (получение значения по адресу)
// variableName == value      -     Сравнение переменной с значением

// ========== Пример использования ==========

package main

import "fmt"

func main() {
    // Объявление переменной с указанием типа
    var a int
    fmt.Println("Default value of 'a' (int):", a) // 0 (по умолчанию для int)

    // Краткая форма объявления переменной (тип выводится автоматически)
    b := "Hello, Go!"
    fmt.Println("Value of 'b':", b)

    // Объявление константы
    const Pi = 3.14
    fmt.Println("Value of Pi:", Pi)

    // Присваивание нового значения переменной
    a = 10
    fmt.Println("Updated value of 'a':", a)

    // Работа с указателями
    var c int = 20
    ptr := &c // Получаем указатель на переменную 'c'
    fmt.Println("Address of 'c':", ptr)    // Адрес переменной 'c'
    fmt.Println("Value of 'c' via pointer:", *ptr) // Разыменовываем указатель для получения значения

    // Сравнение переменных
    d := 10
    e := 20
    fmt.Println("Is 'a' equal to 'd'?", a == d) // true
    fmt.Println("Is 'a' equal to 'e'?", a == e) // false

    // Значение переменной по умолчанию (нулевое значение)
    var f float64
    fmt.Println("Default value of 'f' (float64):", f) // 0.0 (нулевое значение для float64)

    // Множественное объявление переменных
    var x, y int = 3, 4
    fmt.Println("x:", x, "y:", y)

    // Использование пустого идентификатора (для игнорирования значения)
    _, err := fmt.Println("This is a value that is ignored")
    if err != nil {
        fmt.Println("Error:", err)
    }
}
