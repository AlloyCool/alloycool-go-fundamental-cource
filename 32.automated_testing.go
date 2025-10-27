// ========== Go Automated Testing ==========

// В Go для написания автоматических тестов используется пакет testing.
// Тесты обычно пишутся в файлах с расширением _test.go.

// Для запуска тестов используется команда:
// go test

// Пример написания и запуска тестов для функции.

// ========== Пример тестирования функции ==========

package main

import (
	"testing"
	"fmt"
)

// Пример тестируемой функции
func Add(a, b int) int {
	return a + b
}

// ========== Пример теста для функции Add ==========

func TestAdd(t *testing.T) {
	// 1. Простой тест с проверкой корректности результата
	result := Add(1, 1)
	if result != 2 {
		t.Errorf("Add(1, 1) = %d; want 2", result)
	}

	// 2. Параметризованный тест (table-driven test)
	tests := []struct {
		a, b, sum int
	}{
		{1, 1, 2},
		{2, 2, 4},
		{-1, -1, -2},
		{0, 5, 5},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d+%d", tt.a, tt.b), func(t *testing.T) {
			if got := Add(tt.a, tt.b); got != tt.sum {
				t.Errorf("Add(%d, %d) = %d; want %d", tt.a, tt.b, got, tt.sum)
			}
		})
	}
}

// ========== Тестирование ошибок ==========

// Пример функции с ошибкой
func Divide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

// Тестирование функции Divide
func TestDivide(t *testing.T) {
	// 1. Тест на деление на 0
	_, err := Divide(1, 0)
	if err == nil {
		t.Error("Divide(1, 0) should return an error")
	}

	// 2. Тест на успешное деление
	result, err := Divide(10, 2)
	if err != nil {
		t.Errorf("Divide(10, 2) failed: %v", err)
	}
	if result != 5 {
		t.Errorf("Divide(10, 2) = %d; want 5", result)
	}
}

// ========== Бенчмарки ==========

// Пример бенчмарка для функции Add
func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Add(1, 1)
	}
}

// ========== Запуск тестов ==========

// Чтобы запустить тесты, используйте команду:
// go test -v        // Для подробного вывода
// go test -run TestName   // Для запуска конкретного теста
// go test -bench .        // Для запуска бенчмарков
// go test -cover          // Для проверки покрытия тестами

