// ========== Go Defined Types ==========

// В Go можно создавать новые типы, используя ключевое слово `type`. Эти типы могут быть основаны
// на существующих типах данных (например, int, float64, string и т.д.). С помощью определенных типов
// можно добавить дополнительные возможности, такие как методы, которые не доступны для базового типа.

// Основные моменты:
// - Определенные типы позволяют создавать новые типы на основе существующих.
// - Добавление методов к определенному типу.
// - Использование новых типов для улучшения читаемости и удобства работы с кодом.

// ========== Пример использования ==========

package main

import "fmt"

// 1. Определение нового типа на основе int
type Age int

// 2. Определение нового типа на основе string
type Name string

// 3. Добавление метода для типа Age
func (a Age) IsAdult() bool {
	return a >= 18
}

// 4. Добавление метода для типа Name
func (n Name) Greet() {
	fmt.Println("Hello, my name is", n)
}

// 5. Использование определенных типов
func main() {
	// Создаем переменные для определенных типов
	var age Age = 25
	var name Name = "Alice"

	// Вызов метода для типа Age
	if age.IsAdult() {
		fmt.Println("This person is an adult.")
	} else {
		fmt.Println("This person is not an adult.")
	}

	// Вызов метода для типа Name
	name.Greet()

	// Работа с базовыми типами
	var regularAge int = 30
	var regularName string = "Bob"
	
	// Преобразование между определенным типом и базовым типом
	// Можно преобразовать между определенным типом и базовым типом
	var anotherAge Age = Age(regularAge) // Преобразуем int в Age
	var anotherName Name = Name(regularName) // Преобразуем string в Name
	
	fmt.Println("Another age:", anotherAge)
	fmt.Println("Another name:", anotherName)
}
