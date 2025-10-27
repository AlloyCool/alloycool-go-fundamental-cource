// ========== Go Generics Methods ==========

// Generics (Обобщенные типы) позволяют создавать функции и структуры, которые работают с любыми типами данных.
// Это позволяет избежать дублирования кода для различных типов и делает его более универсальным.

// Методы работы с обобщенными типами:
// - type List[T any]            - Определение обобщенного типа с параметром T
// - func Print[T any](value T)  - Определение обобщенной функции, работающей с любым типом
// - constraints                 - Ограничения на типы (например, `constraints.Ordered` для сравнения чисел и строк)
// - comparable                  - Встроенное ограничение, позволяющее сравнивать типы с помощью операторов == и !=
// - ~T                         - Определение "подтипа", который должен быть эквивалентен T или базироваться на нем

// ========== Пример использования ==========

package main

import (
	"fmt"
	"golang.org/x/exp/constraints" // Для расширенных ограничений
)

// Обобщенная функция для вывода значения
func Print[T any](value T) {
	fmt.Println("Value:", value)
}

// Обобщенная функция для поиска максимального значения
func Max[T constraints.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// Обобщенная структура
type Pair[K, V any] struct {
	Key   K
	Value V
}

// Обобщенный метод структуры
func (p Pair[K, V]) Display() {
	fmt.Printf("Key: %v, Value: %v\n", p.Key, p.Value)
}

// Функция с ограничением для поддерживающих сравнение типов
func Compare[T comparable](a, b T) bool {
	return a == b
}

// Пример создания обобщенного типа с подтипом
type Numeric[T ~int | ~float64] struct {
	Value T
}

// Метод обобщенного типа
func (n Numeric[T]) Double() T {
	return n.Value * 2
}

func main() {
	// Пример обобщенной функции
	Print("Hello, Generics!")
	Print(42)
	Print(3.14)

	// Пример обобщенной структуры
	pair := Pair[string, int]{Key: "age", Value: 30}
	pair.Display()

	// Пример использования Max с ограничениями
	fmt.Println("Max of 10 and 20:", Max(10, 20))
	fmt.Println("Max of 3.14 and 2.71:", Max(3.14, 2.71))

	// Пример сравнения с Compare
	fmt.Println("Are 'Go' and 'Go' equal?", Compare("Go", "Go"))
	fmt.Println("Are 42 and 43 equal?", Compare(42, 43))

	// Пример обобщенного типа с подтипами
	num := Numeric[int]{Value: 10}
	fmt.Println("Double of 10:", num.Double())

	numFloat := Numeric[float64]{Value: 5.5}
	fmt.Println("Double of 5.5:", numFloat.Double())
}
