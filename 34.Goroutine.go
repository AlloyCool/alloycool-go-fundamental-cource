// ========== Go Goroutine Methods ==========

// go func()          - Запускает новую горутину для выполнения функции
// runtime.Gosched()  - Позволяет текущей горутине уступить процессор другим горутинам
// runtime.Goexit()   - Завершает выполнение текущей горутины
// runtime.NumGoroutine() - Возвращает количество работающих горутин
// sync.WaitGroup     - Синхронизация горутин с помощью WaitGroup

// Пример использования:
// import (
//     "fmt"
//     "runtime"
//     "sync"
// )

// go func() - Запускает новую горутину для выполнения функции.
go func() {
    fmt.Println("Hello from a goroutine!")
}()

// runtime.Gosched() - Уступает процессор другим горутинам.
go func() {
    fmt.Println("This will run before Gosched")
    runtime.Gosched()
    fmt.Println("This will run after Gosched")
}()

// runtime.Goexit() - Завершает выполнение текущей горутины.
go func() {
    defer fmt.Println("This will run after Goexit")
    runtime.Goexit()
    fmt.Println("This will not run")
}()

// runtime.NumGoroutine() - Возвращает количество работающих горутин.
go func() {
    fmt.Println("Number of goroutines:", runtime.NumGoroutine())
}()

// sync.WaitGroup - Синхронизация горутин с помощью WaitGroup.
var wg sync.WaitGroup
wg.Add(1)
go func() {
    defer wg.Done()
    fmt.Println("Goroutine with WaitGroup")
}()
wg.Wait()

// ========== Пример использования ==========

package main

import (
    "fmt"
    "runtime"
    "sync"
)

func main() {
    // Запуск горутины
    go func() {
        fmt.Println("Hello from a goroutine!")
    }()

    // Уступает процессор другим горутинам
    go func() {
        fmt.Println("This will run before Gosched")
        runtime.Gosched()
        fmt.Println("This will run after Gosched")
    }()

    // Завершает выполнение текущей горутины
    go func() {
        defer fmt.Println("This will run after Goexit")
        runtime.Goexit()
        fmt.Println("This will not run")
    }()

    // Возвращает количество работающих горутин
    go func() {
        fmt.Println("Number of goroutines:", runtime.NumGoroutine())
    }()

    // Синхронизация горутин с помощью WaitGroup
    var wg sync.WaitGroup
    wg.Add(1)
    go func() {
        defer wg.Done()
        fmt.Println("Goroutine with WaitGroup")
    }()
    wg.Wait()
    
    // Даем возможность горутинам завершиться
    runtime.Gosched()
}
