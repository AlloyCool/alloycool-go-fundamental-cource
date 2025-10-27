// ========== Go Interface Methods ==========

// type interfaceName interface { ... }        - Объявление интерфейса с методами
// methodName()                               - Объявление метода интерфейса
// var variable interfaceName                 - Создание переменной типа интерфейса
// type assertion                             - Приведение типа интерфейса к конкретному типу (type assertion)
// variable.(type)                            - Проверка типа интерфейса (type switch)
// interfaceName == nil                       - Проверка на nil для интерфейса

// ========== Пример использования ==========

package main

import "fmt"

// Объявление интерфейса
type Speaker interface {
    speak() string  // Метод, который должны реализовать все типы, которые реализуют этот интерфейс
}

// Структура Person
type Person struct {
    Name string
}

// Метод структуры Person, который реализует интерфейс Speaker
func (p Person) speak() string {
    return fmt.Sprintf("Hello, my name is %s!", p.Name)
}

// Структура Animal
type Animal struct {
    Species string
}

// Метод структуры Animal, который реализует интерфейс Speaker
func (a Animal) speak() string {
    return fmt.Sprintf("I am a %s!", a.Species)
}

// Функция, принимающая интерфейс в качестве параметра
func introduce(s Speaker) {
    fmt.Println(s.speak())  // Вызов метода speak() у интерфейса Speaker
}

// Пример использования type assertion
func typeAssertionExample(s Speaker) {
    // Приведение типа интерфейса к конкретному типу (Person)
    if p, ok := s.(Person); ok {
        fmt.Println("This is a Person:", p.Name)
    } else {
        fmt.Println("This is not a Person")
    }
}

// Пример использования type switch
func typeSwitchExample(s Speaker) {
    // Проверка типа с помощью type switch
    switch v := s.(type) {
    case Person:
        fmt.Println("Person:", v.Name)
    case Animal:
        fmt.Println("Animal:", v.Species)
    default:
        fmt.Println("Unknown type")
    }
}

func main() {
    // Создание объектов
    person := Person{Name: "Alice"}
    animal := Animal{Species: "Dog"}

    // Использование интерфейса
    introduce(person)  // Вызов метода интерфейса для Person
    introduce(animal)  // Вызов метода интерфейса для Animal

    // Пример type assertion
    typeAssertionExample(person)
    typeAssertionExample(animal)

    // Пример type switch
    typeSwitchExample(person)
    typeSwitchExample(animal)

    // Проверка интерфейса на nil
    var speaker Speaker  // nil интерфейс
    if speaker == nil {
        fmt.Println("The interface is nil.")
    }
}




// УПРОЩЕННАЯ ВЕРСИЯ 


package main

import "fmt"

// Интерфейс Speaker
type Speaker interface {
    speak() string
}

// Структура Person
type Person struct {
    Name string
}

// Метод speak для Person
func (p Person) speak() string {
    return fmt.Sprintf("Hello my name is %s", p.Name)
}

// Функция, принимающая интерфейс Speaker
func introduce(s Speaker) {
    fmt.Println(s.speak())
}

// Пример type assertion
func typeAssertionExample(s Speaker) {
    if p, ok := s.(Person); ok {
        fmt.Println("This is a Person:", p.Name)
    } else {
        fmt.Println("This is not a Person")
    }
}

// Пример type switch
func typeSwitchExample(s Speaker) {
    switch v := s.(type) {
    case Person:
        fmt.Println("Person:", v.Name)
    default:
        fmt.Println("Unknown type")
    }
}

func main() {
    person1 := Person{Name: "Alloy"}

    introduce(person1)
    typeAssertionExample(person1)
    typeSwitchExample(person1)

    var s Speaker
    if s == nil {
        fmt.Println("The interface is nil.")
    }
}
