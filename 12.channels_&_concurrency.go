// ========== Go Channels & Concurrency Methods ==========

// Каналы (Channels) — это основной механизм синхронизации и передачи данных между горутинами.
// Канал позволяет передавать данные между горутинами без явной блокировки, синхронизируя их выполнение.

// Основные операции и методы работы с каналами:
// - var ch chan type             - Объявление канала, где type — это тип данных, которые будет передавать канал
// - ch := make(chan type)        - Создание канала с использованием make
// - ch <- value                  - Отправка значения в канал
// - value := <-ch                - Получение значения из канала
// - close(ch)                    - Закрытие канала, сигнализирует другим горутинам, что больше не будет отправки
// - range ch                     - Итерация по каналу, когда канал закрыт и все данные извлечены
// - select                       - Оператор select позволяет работать с несколькими каналами, выбирая доступный канал
// - select { case ch1 <- val: ... } - Ожидание событий от нескольких каналов
// - <-ch                         - Получение значения из канала в блокирующем режиме
// - chan<- type                  - Канал только для отправки
// - <-chan type                  - Канал только для получения
// - make(chan type, buffer_size)  - Буферизированный канал с заданным размером

// ========== Пример использования ==========

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// 1. Объявление канала
	ch := make(chan int) // Создание канала для целых чисел
	fmt.Println("Channel created:", ch)

	// 2. Отправка данных в канал
	go func() {
		for i := 0; i < 5; i++ {
			ch <- i // Отправляем данные в канал
			fmt.Println("Sent to channel:", i)
			time.Sleep(time.Millisecond * 500) // Добавляем задержку для демонстрации работы горутин
		}
		close(ch) // Закрываем канал после отправки всех данных
	}()

	// 3. Получение данных из канала
	for value := range ch { // Итерация по каналу
		fmt.Println("Received from channel:", value)
	}

	// 4. Использование оператора select для работы с несколькими каналами
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(time.Second * 2)
		ch1 <- "Message from ch1"
	}()

	go func() {
		time.Sleep(time.Second * 1)
		ch2 <- "Message from ch2"
	}()

	select {
	case msg1 := <-ch1:
		fmt.Println("Received from ch1:", msg1)
	case msg2 := <-ch2:
		fmt.Println("Received from ch2:", msg2)
	case <-time.After(time.Second * 3): // Таймаут в 3 секунды
		fmt.Println("Timeout")
	}

	// 5. Пример с WaitGroup для синхронизации горутин
	var wg sync.WaitGroup

	wg.Add(1) // Увеличиваем счетчик на 1
	go func() {
		defer wg.Done() // Уменьшаем счетчик на 1
		time.Sleep(time.Second)
		fmt.Println("Goroutine finished")
	}()

	wg.Wait() // Ожидаем завершения всех горутин

	// 6. Использование Buffered Channel
	buffCh := make(chan int, 2) // Создаем буферизированный канал с размером 2
	buffCh <- 1
	buffCh <- 2
	// buffCh <- 3 // Ошибка: канал переполнен
	fmt.Println("Buffered channel values:", <-buffCh, <-buffCh)

	// 7. Использование Channel Directions
	chanSend := make(chan<- int) // Канал только для отправки
	chanReceive := make(<-chan int) // Канал только для получения

	go func() {
		chanSend <- 10
	}()

	go func() {
		val := <-chanReceive
		fmt.Println("Received value:", val)
	}()

	// 8. Использование select с каналами и таймаутом
	select {
	case msg := <-ch:
		fmt.Println("Received from channel with timeout:", msg)
	case <-time.After(time.Second * 2): // Таймаут 2 секунды
		fmt.Println("Timeout occurred")
	}

	// 9. Пример закрытия канала и проверка на закрытие
	done := make(chan bool)

	go func() {
		fmt.Println("Performing work...")
		time.Sleep(time.Second)
		done <- true // Отправляем сигнал о завершении работы
		close(done)  // Закрываем канал
	}()

	// Получение сигнала о завершении
	<-done
	fmt.Println("Work completed, channel closed")

	// 10. Синхронизация с помощью sync.Mutex (блокировка данных)
	var mu sync.Mutex
	mu.Lock() // Блокировка
	fmt.Println("Critical section accessed")
	mu.Unlock() // Разблокировка
}

// Функция, которая использует только канал для получения значений
func receiveData(ch <-chan int) {
	val := <-ch
	fmt.Println("Received data:", val)
}

// Функция, которая использует только канал для отправки значений
func sendData(ch chan<- int, value int) {
	ch <- value
	fmt.Println("Sent data:", value)
}
