// ========== Go Struct Methods ==========

// type structName struct { ... }     - Объявление структуры с полями
// structName{}                        - Создание экземпляра структуры с пустыми значениями
// structName{field1: value, ...}      - Создание экземпляра структуры с инициализацией полей
// &structName                         - Получение указателя на структуру
// fieldName                           - Доступ к полю структуры
// pointerToStruct.fieldName           - Доступ к полю структуры через указатель
// methodName(receiver type)           - Объявление метода для структуры (метод с receiver)
    
// ========== Пример использования ==========

package main

import "fmt"

// Объявление структуры
type Person struct {
    Name    string
    Age     int
    Address string
}

// Метод для структуры Person
func (p Person) greet() {
    fmt.Printf("Hello, my name is %s and I am %d years old.\n", p.Name, p.Age)
}

// Метод с указателем (изменяет структуру)
func (p *Person) updateAddress(newAddress string) {
    p.Address = newAddress
}

func main() {
    // Создание структуры с инициализацией полей
    person1 := Person{Name: "Alice", Age: 30, Address: "123 Main St"}

    // Доступ к полям структуры
    fmt.Println("Name:", person1.Name)
    fmt.Println("Age:", person1.Age)
    fmt.Println("Address:", person1.Address)

    // Вызов метода для структуры
    person1.greet()

    // Создание структуры с использованием указателя
    person2 := &Person{Name: "Bob", Age: 25, Address: "456 Oak St"}

    // Изменение поля структуры через метод с указателем
    person2.updateAddress("789 Pine St")
    fmt.Println("Updated Address of Bob:", person2.Address)

    // Структура с нулевыми значениями
    var person3 Person
    fmt.Println("Person3 (default):", person3) // { Name: "", Age: 0, Address: "" }

    // Создание экземпляра с пустыми значениями
    person4 := Person{}
    fmt.Println("Person4 (empty):", person4) // { Name: "", Age: 0, Address: "" }
}


// Простой пример: struct с полем interface

// Ниже минимальный, полностью рабочий пример, 
// который показывает, как структура User содержит 
// поле S Sender, и как разные реализации интерфейса
//  можно подставлять в это поле.


package main

import (
    "fmt"
)

// Sender — интерфейс
type Sender interface {
    SendMessage(msg string) error
    ID() string
}

// User — структура с полем интерфейса
type User struct {
    ID   string
    Name string
    S    Sender
}

// Рeализация 1: ConsoleSender
type ConsoleSender struct {
    id string
}

func (c *ConsoleSender) SendMessage(msg string) error {
    fmt.Printf("ConsoleSender[%s] -> %s\n", c.id, msg)
    return nil
}
func (c *ConsoleSender) ID() string { return c.id }

// Реализация 2: LoggerSender
type LoggerSender struct {
    id string
}

func (l *LoggerSender) SendMessage(msg string) error {
    // В реале можно логировать; здесь просто форматируем немного иначе
    fmt.Printf("LoggerSender(%s): %s\n", l.id, msg)
    return nil
}
func (l *LoggerSender) ID() string { return l.id }

func main() {
    // Создаём конкретные отправители
    console := &ConsoleSender{id: "c1"}
    logger := &LoggerSender{id: "l1"}

    // Создаём пользователей и "внедряем" нужную реализацию интерфейса
    u1 := User{ID: "u1", Name: "Alice", S: console}
    u2 := User{ID: "u2", Name: "Bob", S: logger}

    // Используем поле S без проверки конкретного типа
    u1.S.SendMessage("Hello from Alice")
    u2.S.SendMessage("Hello from Bob")

    // Можно менять реализацию на лету
    u1.S = logger
    u1.S.SendMessage("Now Alice logs via LoggerSender")
}
