// ========== Go String Methods ==========

// Строки в Go представляют собой неизменяемую последовательность символов в формате UTF-8.
// Это значит, что каждая строка является фиксированной длины, и для изменения содержимого строки
// необходимо создать новую строку. Строки широко используются для хранения текстовых данных
// и имеют множество методов для манипуляции, таких как изменение регистра, разделение и объединение строк,
// поиск подстрок и другие операции.

// Методы работы со строками:
// - string                      - Строки в Go неизменяемы, являются последовательностью символов UTF-8
// - len(s)                      - Возвращает длину строки (количество байтов, а не символов)
// - s[i]                        - Индексация строки (возвращает байт на указанной позиции)
// - s[start:end]                - Срез строки (от индекса start до end, не включая end)
// - fmt.Sprintf(format, ...)    - Форматированная строка (с использованием переменных, типа printf)
// - fmt.Sprintf("%q", s)        - Экранирование строки в виде литерала (для вывода)
// - strings.ToLower(s)          - Преобразование строки в нижний регистр
// - strings.ToUpper(s)          - Преобразование строки в верхний регистр
// - strings.Contains(s, substr) - Проверка, содержится ли подстрока в строке
// - strings.HasPrefix(s, prefix)- Проверка, начинается ли строка с префикса
// - strings.HasSuffix(s, suffix)- Проверка, заканчивается ли строка суффиксом
// - strings.Split(s, sep)       - Разделение строки на срез строк по разделителю sep
// - strings.Join(slice, sep)    - Объединение среза строк в одну строку с разделителем sep
// - strings.Replace(s, old, new, n) - Заменяет первые n вхождений подстроки old на new
// - strings.Index(s, substr)    - Возвращает индекс первого вхождения подстроки substr в строку
// - strings.LastIndex(s, substr) - Возвращает индекс последнего вхождения подстроки substr в строку
// - strings.Trim(s, cutset)      - Обрезает символы из начала и конца строки, указанные в cutset
// - strings.TrimSpace(s)         - Обрезает пробелы с начала и конца строки
// - strings.Compare(s1, s2)      - Сравнение строк (возвращает 0, если строки равны, <0 если s1 < s2, >0 если s1 > s2)
// - fmt.Println(s)               - Вывод строки в консоль

// ========== Пример использования ==========

package main

import (
	"fmt"
	"strings"
)

func main() {
	// 1. Создание строк
	var str1 string = "Hello, Go!"
	var str2 string = "hello, go!"
	fmt.Println("Initial string:", str1)

	// 2. Длина строки
	fmt.Println("Length of str1:", len(str1))

	// 3. Индексация строки
	fmt.Println("First character of str1:", str1[0])

	// 4. Срез строки
	subStr := str1[0:5] // От индекса 0 до 5 (не включая 5)
	fmt.Println("Substring of str1:", subStr)

	// 5. Преобразование в нижний регистр
	fmt.Println("str2 in lower case:", strings.ToLower(str2))

	// 6. Преобразование в верхний регистр
	fmt.Println("str2 in upper case:", strings.ToUpper(str2))

	// 7. Проверка наличия подстроки
	fmt.Println("Does str1 contain 'Go'?", strings.Contains(str1, "Go"))

	// 8. Проверка префикса
	fmt.Println("Does str1 start with 'Hello'?", strings.HasPrefix(str1, "Hello"))

	// 9. Проверка суффикса
	fmt.Println("Does str1 end with 'Go!'?", strings.HasSuffix(str1, "Go!"))

	// 10. Разделение строки
	words := strings.Split(str1, ", ")
	fmt.Println("Words in str1:", words)

	// 11. Объединение строк
	joined := strings.Join(words, " - ")
	fmt.Println("Joined words:", joined)

	// 12. Заменить подстроку
	replaced := strings.Replace(str1, "Go", "Golang", 1)
	fmt.Println("Replaced string:", replaced)

	// 13. Индекс первого вхождения подстроки
	fmt.Println("Index of 'Go' in str1:", strings.Index(str1, "Go"))

	// 14. Индекс последнего вхождения подстроки
	fmt.Println("Last index of 'o' in str1:", strings.LastIndex(str1, "o"))

	// 15. Обрезание символов
	trimmed := strings.Trim(str1, "Helo! ")
	fmt.Println("Trimmed string:", trimmed)

	// 16. Обрезание пробелов
	strWithSpaces := "  Hello, Go!  "
	trimmedSpace := strings.TrimSpace(strWithSpaces)
	fmt.Println("Trimmed spaces:", trimmedSpace)

	// 17. Сравнение строк
	fmt.Println("Comparison of str1 and str2:", strings.Compare(str1, str2))

	// 18. Форматирование строки
	formattedStr := fmt.Sprintf("Formatted: %s", str1)
	fmt.Println(formattedStr)

	// 19. Экранирование строки
	escapedStr := fmt.Sprintf("%q", str1)
	fmt.Println("Escaped string:", escapedStr)
}
