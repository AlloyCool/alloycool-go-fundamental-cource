// ========== Go Packages ==========

// package packageName            - Объявление пакета с именем packageName
// import "package/path"          - Импорт пакета
// func functionName()            - Функция в пакете
// var variableName type          - Переменная в пакете
// const constantName type        - Константа в пакете
// type typeName struct { ... }    - Структура в пакете
// type typeName interface { ... } - Интерфейс в пакете
// init()                         - Функция, выполняющаяся при инициализации пакета
// New()                          - Функция-конструктор для создания нового объекта пакета

// ========== Пример использования ==========

package main

import (
    "fmt"
    "mypackage" // Импорт собственного пакета
)

// 1. Объявление функции в главном пакете
func greet() {
    fmt.Println("Hello, Go!")
}

func main() {
    greet() // Вызов функции из главного пакета

    // 2. Вызов функции из внешнего пакета
    result := mypackage.Add(3, 4) // Используем функцию из пакета mypackage
    fmt.Println("Sum:", result)

    // 3. Использование переменной из пакета
    fmt.Println("Constant from package:", mypackage.PI)

    // 4. Использование структуры и методов из пакета
    person := mypackage.NewPerson("John", 30)
    fmt.Println(person.Introduce()) // Вызов метода структуры

    // 5. Работа с интерфейсами
    var describable mypackage.Describable
    describable = person
    fmt.Println(describable.Description()) // Вызов метода интерфейса
}

