// ========== Go Map Methods ==========

// make(map[type1]type2)           - Создание карты с заданными типами ключей и значений
// map[key] = value               - Добавление элемента в карту
// value = map[key]               - Получение значения по ключу
// delete(map, key)               - Удаление элемента из карты по ключу
// _, exists := map[key]          - Проверка на существование ключа в карте (если ключ существует, exists == true)
// len(map)                       - Возвращает количество элементов в карте
// for key, value := range map    - Итерация по карте (ключи и значения)

// ========== Пример использования ==========



// func main() {
//     // 1. Создание карты с помощью make
//     students := make(map[string]int) // Карта с ключами типа string и значениями типа int
//     fmt.Println("Initial map:", students)

//     // 2. Добавление элементов в карту
//     students["Alice"] = 25
//     students["Bob"] = 30
//     students["Charlie"] = 22
//     fmt.Println("Map after adding elements:", students)

//     // 3. Получение значения по ключу
//     age, exists := students["Alice"]
//     if exists {
//         fmt.Println("Age of Alice:", age)
//     } else {
//         fmt.Println("Alice is not in the map")
//     }

//     // 4. Удаление элемента из карты
//     delete(students, "Bob") // Удаляем элемент с ключом "Bob"
//     fmt.Println("Map after deleting Bob:", students)

//     // 5. Проверка на существование ключа в карте
//     _, exists = students["Bob"]
//     fmt.Println("Does Bob exist in the map?", exists)

//     // 6. Длина карты
//     fmt.Println("Length of map:", len(students))

//     // 7. Итерация по карте с использованием range
//     fmt.Println("Iterating over the map:")
//     for name, age := range students {
//         fmt.Printf("Name: %s, Age: %d\n", name, age)
//     }

//     // 8. Инициализация карты с элементами
//     books := map[string]int{
//         "The Go Programming Language": 500,
//         "Go in Action":               350,
//         "Learning Go":               420,
//     }
//     fmt.Println("Initialized map:", books)

//     // 9. Обновление значения в карте
//     students["Alice"] = 26 // Обновляем возраст Алисы
//     fmt.Println("Updated map:", students)

//     // 10. Создание карты с nil значением
//     var nilMap map[string]int
//     fmt.Println("Nil map:", nilMap)
//     if nilMap == nil {
//         fmt.Println("Nil map is nil")
//     }

//     // 11. Копирование карты
//     copiedMap := make(map[string]int)
//     for k, v := range students {
//         copiedMap[k] = v
//     }
//     fmt.Println("Copied map:", copiedMap)
// }

// // Функция для поиска ключа в карте
// func keyExistsInMap(m map[string]int, key string) bool {
//     _, exists := m[key]
//     return exists
// }

// // Функция для получения всех ключей карты
// func getKeys(m map[string]int) []string {
//     var keys []string
//     for k := range m {
//         keys = append(keys, k)
//     }
//     return keys
// }
