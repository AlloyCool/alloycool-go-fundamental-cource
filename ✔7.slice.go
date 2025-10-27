// ========== Go Slice Methods ==========

// var slice []type           - Объявление среза (срез не имеет фиксированного размера)
// append(slice, values...)   - Добавление элементов в срез (увеличивает размер среза)
// copy(dst, src)             - Копирование элементов из одного среза в другой
// len(slice)                 - Возвращает длину среза (количество элементов)
// cap(slice)                 - Возвращает емкость среза (количество элементов, которые могут быть сохранены без перераспределения памяти)
// slice[start:end]           - Получение подмножества среза (срез от индекса start до end, не включая end)
// slice[start:]              - Получение подмножества среза от start до конца
// slice[:end]                - Получение подмножества среза от начала до end
// slice[:]                   - Создание копии всего среза
// slice = append(slice, value) - Добавление одного элемента в срез
// slice == otherSlice        - Сравнение двух срезов (одинаковые ли они по содержимому)
// range slice                 - Итерация по срезу (с получением индекса и значения)
// make([]type, len, cap)     - Создание среза с заданной длиной и емкостью

// ========== Пример использования ==========


// Типы обьявления срезов 

	// 1. Через var + отдельная инициализация:

	// var names []string          // ✅ объявление
	// names = []string{"Susanna"} // ✅ инициализация
	// names = append(names, "Alloy")
	// fmt.Println(names)

	// 2. Через :=

	// names := []string{"Susanna"} // ✅
	// names = append(names, "Alloy")
	// fmt.Println(names)

	// 3. Через make() — если хочешь пустой срез с capacity:

	// names := make([]string, 0, 5) // ✅ пустой, но с запасом
	// names = append(names, "Susanna", "Alloy")
	// fmt.Println(names)
    

package main

import "fmt"

func main() {
    // 1. Объявление среза
    var numbers []int // Пустой срез без элементов
    fmt.Println("Initial slice:", numbers)

    // 2. Добавление элементов в срез с помощью append
    numbers = append(numbers, 1, 2, 3, 4, 5)
    fmt.Println("Slice after append:", numbers)

    // 3. Добавление одного элемента в срез
    numbers = append(numbers, 6)
    fmt.Println("Slice after adding one element:", numbers)

    // 4. Получение подмножества среза (срез от индекса start до end)
    subSlice := numbers[2:5] // Элементы с индексами 2, 3, 4
    fmt.Println("Sub-slice from index 2 to 5:", subSlice)

    // 5. Получение подмножества среза от start до конца
    subSlice2 := numbers[2:]
    fmt.Println("Sub-slice from index 2 to end:", subSlice2)

    // 6. Получение подмножества среза от начала до end
    subSlice3 := numbers[:4] // Элементы с индексами 0, 1, 2, 3
    fmt.Println("Sub-slice from start to index 4:", subSlice3)

    // 7. Создание копии всего среза
    fullCopy := append([]int(nil), numbers...) // Копируем срез в новый
    fmt.Println("Full copy of the slice:", fullCopy)

    // 8. Копирование одного среза в другой
    dst := make([]int, len(numbers))
    copy(dst, numbers) // Копируем элементы из numbers в dst
    fmt.Println("Destination slice after copy:", dst)

    // 9. Длина и емкость среза
    fmt.Println("Length of numbers:", len(numbers))
    fmt.Println("Capacity of numbers:", cap(numbers))

    // 10. Итерация по срезу с использованием range
    fmt.Println("Iterating over the slice using range:")
    for i, v := range numbers {
        fmt.Printf("Index: %d, Value: %d\n", i, v)
    }

    // 11. Сравнение двух срезов
    slice1 := []int{1, 2, 3}
    slice2 := []int{1, 2, 3}
    slice3 := []int{4, 5, 6}
    fmt.Println("Are slice1 and slice2 equal?", compareSlices(slice1, slice2)) // true
    fmt.Println("Are slice1 and slice3 equal?", compareSlices(slice1, slice3)) // false

    // 12. Модификация элементов среза
    numbers[1] = 100
    fmt.Println("Modified numbers slice:", numbers)

    // 13. Создание среза с заданной длиной и емкостью с помощью make
    newSlice := make([]int, 3, 5)
    fmt.Println("New slice created with make:", newSlice)

    // 14. Удаление элемента из среза (пример удаления элемента по индексу)
    numbers = append(numbers[:2], numbers[3:]...) // Удаляем элемент с индексом 2
    fmt.Println("Slice after deletion:", numbers)

    // 15. Объединение срезов
    slice1 = []int{1, 2, 3}
    slice2 = []int{4, 5, 6}
    combined := append(slice1, slice2...)
    fmt.Println("Combined slice:", combined)

    // 16. Переворачивание среза
    reverseSlice(numbers)
    fmt.Println("Reversed slice:", numbers)

    // 17. Удаление дубликатов в срезе
    numbers = []int{1, 2, 2, 3, 4, 4, 5}
    numbers = removeDuplicates(numbers)
    fmt.Println("Slice after removing duplicates:", numbers)

    // 18. Сравнение срезов
    slice1 = []int{1, 2, 3}
    slice2 = []int{1, 2, 3}
    fmt.Println("Are slice1 and slice2 equal?", compareSlices(slice1, slice2)) // true
}

func compareSlices(slice1, slice2 []int) bool {
    if len(slice1) != len(slice2) {
        return false
    }
    for i := range slice1 {
        if slice1[i] != slice2[i] {
            return false
        }
    }
    return true
}

// Переворачивает срез на месте
func reverseSlice(slice []int) {
    for i := 0; i < len(slice)/2; i++ {
        slice[i], slice[len(slice)-i-1] = slice[len(slice)-i-1], slice[i]
    }
}

// Удаляет дубликаты из среза
func removeDuplicates(slice []int) []int {
    seen := make(map[int]bool)
    var result []int
    for _, v := range slice {
        if !seen[v] {
            result = append(result, v)
            seen[v] = true
        }
    }
    return result
}
