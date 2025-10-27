// ========== Go Alias ==========

// В Go можно создавать псевдонимы (алиасы) для типов, переменных, функций и пакетов.
// Это может быть полезно для улучшения читаемости кода, предотвращения конфликтов имен
// или для использования более коротких и понятных имен.

// Методы создания псевдонимов:
// - type aliasName type         - Создание псевдонима для типа
// - var aliasName = value       - Создание псевдонима для переменной
// - func aliasName(...)         - Создание псевдонима для функции
// - import aliasName "path"     - Импорт пакета с псевдонимом
// - type aliasName = original   - Присваивание существующему типу псевдонима

// ========== Пример использования ==========

package main

import (
	"fmt"
	"time"
)

// 1. Псевдоним для типа
type MyInt int  // Создаем псевдоним для типа int, чтобы использовать MyInt вместо int

// 2. Псевдоним для структуры
type Person struct {
	Name string
	Age  int
}

// 3. Псевдоним для функции
type Adder func(a, b int) int

// 4. Псевдоним для пакета
import (
	mathAlias "math"  // Импортируем пакет "math" с псевдонимом mathAlias
)

// 5. Пример использования псевдонимов

func main() {
	// 1. Использование псевдонима типа
	var x MyInt = 10
	fmt.Println("Value of x:", x)

	// 2. Использование псевдонима для структуры
	p := Person{Name: "John", Age: 30}
	fmt.Println("Person:", p.Name, p.Age)

	// 3. Использование псевдонима для функции
	add := Adder(func(a, b int) int {
		return a + b
	})
	fmt.Println("Sum:", add(5, 7))

	// 4. Использование псевдонима для пакета
	fmt.Println("Pi from mathAlias:", mathAlias.Pi)

	// 5. Использование стандартных типов с псевдонимами
	duration := time.Hour
	fmt.Println("One hour in seconds:", duration.Seconds())
}

