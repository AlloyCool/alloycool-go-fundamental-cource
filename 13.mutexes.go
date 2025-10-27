// ========== Go Mutexes Methods ==========

// Mutex используется для синхронизации доступа к общим данным между горутинами.
// Это механизм, который позволяет гарантировать, что только одна горутина будет иметь доступ
// к данным в определенный момент времени, тем самым предотвращая гонки данных.

// Основные методы и операции с Mutex:
// - var mu sync.Mutex               - Объявление Mutex для синхронизации горутин
// - mu.Lock()                       - Блокировка Mutex, запрещает доступ другим горутинам
// - mu.Unlock()                     - Разблокировка Mutex, разрешает доступ другим горутинам
// - mu.RLock()                      - Блокировка для чтения (чтение без блокировки для других горутин)
// - mu.RUnlock()                    - Разблокировка для чтения, освобождение ресурса для других горутин
// - sync.Mutex{}                   - Создание нового объекта Mutex
// - sync.RWMutex                   - Используется для параллельного чтения и записи (для более сложных случаев)

// ========== Пример использования ==========

package main

import (
	"fmt"
	"sync"
	"time"
)

var counter int
var mu sync.Mutex // Создание объекта Mutex для синхронизации

func main() {
	// Пример базового использования Mutex
	fmt.Println("Initial counter value:", counter)

	// Запуск 10 горутин, каждая увеличивает значение counter
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go incrementCounter(&wg)
	}

	// Ожидаем завершения всех горутин
	wg.Wait()
	fmt.Println("Final counter value:", counter)

	// Пример использования RWMutex для параллельного чтения
	rwMutexExample()

	// Пример использования Mutex с использованием defer для автоматического освобождения
	mu.Lock()
	defer mu.Unlock() // Разблокировка произойдёт при выходе из функции
	counter++
	fmt.Println("Counter after deferred Lock/Unlock:", counter)
}

// Функция, которая увеличивает счетчик с использованием Mutex
func incrementCounter(wg *sync.WaitGroup) {
	defer wg.Done()

	mu.Lock() // Блокируем доступ к ресурсу
	defer mu.Unlock() // Разблокируем после завершения работы с ресурсом

	// Симуляция работы
	time.Sleep(time.Millisecond * 100)
	counter++
	fmt.Println("Incremented counter:", counter)
}

// Пример с использованием RWMutex для параллельных операций чтения
func rwMutexExample() {
	var rwMutex sync.RWMutex

	// Используем RWMutex для параллельного чтения
	rwMutex.RLock() // Чтение без блокировки для других читателей
	fmt.Println("Reading data (without locking for other readers)...")
	time.Sleep(time.Millisecond * 200)
	rwMutex.RUnlock() // Разблокируем для других читателей

	// Используем RWMutex для записи, что блокирует других читателей
	rwMutex.Lock()
	fmt.Println("Writing data (other readers are blocked)...")
	time.Sleep(time.Millisecond * 500)
	rwMutex.Unlock() // Разблокировка после записи
}

// Пример с использованием Mutex для гарантированной блокировки при доступе
func criticalSection() {
	mu.Lock()   // Блокируем критическую секцию
	defer mu.Unlock() // Обязательно разблокируем при выходе из функции
	// Работа с критической секцией
	fmt.Println("Inside critical section")
}
