// ========== Go Sleep ==========

// Функция time.Sleep приостанавливает выполнение программы на заданное время.
// Время указывается как объект типа time.Duration, который может быть задан
// в различных единицах времени (секунды, миллисекунды, микросекунды и т. д.).

// Время в Go обычно представлено в виде Duration — это число, выраженное в наносекундах,
// но его можно удобно задавать через константы, например, time.Second, time.Millisecond.


// ========== Пример использования ==========

package main

import (
	"fmt"
	"time"
)

func main() {
	// 1. Простой пример с задержкой в 2 секунды
	fmt.Println("Start sleeping for 2 seconds...")
	time.Sleep(2 * time.Second) // Пауза на 2 секунды
	fmt.Println("Awoke after 2 seconds!")

	// 2. Задержка с меньшими единицами времени
	fmt.Println("Start sleeping for 500 milliseconds...")
	time.Sleep(500 * time.Millisecond) // Пауза на 500 миллисекунд
	fmt.Println("Awoke after 500 milliseconds!")

	// 3. Задержка с микросекундами
	fmt.Println("Start sleeping for 100 microseconds...")
	time.Sleep(100 * time.Microsecond) // Пауза на 100 микросекунд
	fmt.Println("Awoke after 100 microseconds!")

	// 4. Бесконечный цикл с паузами
	for i := 1; i <= 5; i++ {
		fmt.Printf("Tick %d\n", i)
		time.Sleep(1 * time.Second) // Пауза на 1 секунду в каждой итерации
	}
}
