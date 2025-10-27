// Регулярные выражения (RegExp) в Go
// Регулярные выражения - это мощный инструмент для поиска и манипуляции текстом. Они позволяют создавать шаблоны для соответствия строкам или их частям,
// что делает их незаменимыми для задач проверки ввода, поиска и замены текста, а также извлечения данных из строк.

// Список всех методов и атрибутов:

// Методы:
// Find - Ищет первое совпадение.
// FindAll - Ищет все совпадения.
// FindString - Ищет первое совпадение и возвращает строку.
// FindAllString - Ищет все совпадения и возвращает строки.
// Match - Проверяет соответствие строки регулярному выражению.
// ReplaceAllString - Заменяет все совпадения на заданную строку.
// Split - Разделяет строку с использованием регулярного выражения.

// Пример использования:
// import (
//     "fmt"
//     "regexp"
// )

// Find - Ищет первое совпадение. Возвращает байтовый срез.
pattern := regexp.MustCompile(`hello`)
resultFind := pattern.Find([]byte("hello world"))
fmt.Println(string(resultFind)) // "hello"

// FindAll - Ищет все совпадения. Возвращает срез байтовых срезов.
resultFindAll := pattern.FindAll([]byte("hello hello world"), -1)
for _, v := range resultFindAll {
    fmt.Println(string(v)) // "hello" "hello"
}

// FindString - Ищет первое совпадение и возвращает строку.
resultFindString := pattern.FindString("hello world")
fmt.Println(resultFindString) // "hello"

// FindAllString - Ищет все совпадения и возвращает строки.
resultFindAllString := pattern.FindAllString("hello hello world", -1)
fmt.Println(resultFindAllString) // ["hello", "hello"]

// Match - Проверяет соответствие строки регулярному выражению. Возвращает true или false.
resultMatch := pattern.Match([]byte("hello world"))
fmt.Println(resultMatch) // true

// ReplaceAllString - Заменяет все совпадения на заданную строку.
resultReplaceAllString := pattern.ReplaceAllString("hello world", "hi")
fmt.Println(resultReplaceAllString) // "hi world"

// Split - Разделяет строку с использованием регулярного выражения.
resultSplit := pattern.Split("hello world hello", -1)
fmt.Println(resultSplit) // ["", " world ", ""]

// Специальные символы регулярных выражений:
// \d - Соответствует любой цифре (0-9).
pattern = regexp.MustCompile(`\d+`)
resultMatch = pattern.Match([]byte("123"))
fmt.Println(resultMatch) // true

// \D - Соответствует любому нецифровому символу.
pattern = regexp.MustCompile(`\D+`)
resultMatch = pattern.Match([]byte("abc"))
fmt.Println(resultMatch) // true

// \w - Соответствует любому словесному символу (буквы, цифры, подчеркивание).
pattern = regexp.MustCompile(`\w+`)
resultMatch = pattern.Match([]byte("word123"))
fmt.Println(resultMatch) // true

// \W - Соответствует любому несловесному символу.
pattern = regexp.MustCompile(`\W+`)
resultMatch = pattern.Match([]byte("!@#"))
fmt.Println(resultMatch) // true

// \s - Соответствует любому пробельному символу.
pattern = regexp.MustCompile(`\s+`)
resultMatch = pattern.Match([]byte(" "))
fmt.Println(resultMatch) // true

// \S - Соответствует любому непробельному символу.
pattern = regexp.MustCompile(`\S+`)
resultMatch = pattern.Match([]byte("word"))
fmt.Println(resultMatch) // true

// \b - Соответствует границе слова.
pattern = regexp.MustCompile(`\bworld\b`)
resultMatch = pattern.Match([]byte("hello world"))
fmt.Println(resultMatch) // true

// \B - Соответствует позиции, не являющейся границей слова.
pattern = regexp.MustCompile(`\Bworld\B`)
resultMatch = pattern.Match([]byte("hello world"))
fmt.Println(resultMatch) // false

// ^ - Соответствует началу строки.
pattern = regexp.MustCompile(`^hello`)
resultMatch = pattern.Match([]byte("hello world"))
fmt.Println(resultMatch) // true

// $ - Соответствует концу строки.
pattern = regexp.MustCompile(`world$`)
resultMatch = pattern.Match([]byte("hello world"))
fmt.Println(resultMatch) // true

// . - Соответствует любому символу, кроме символа новой строки.
pattern = regexp.MustCompile(`h.llo`)
resultMatch = pattern.Match([]byte("hello"))
fmt.Println(resultMatch) // true

// [...] - Соответствует любому символу из набора.
pattern = regexp.MustCompile(`h[eao]llo`)
resultMatch = pattern.Match([]byte("hallo"))
fmt.Println(resultMatch) // true

// [^...] - Соответствует любому символу, не входящему в набор.
pattern = regexp.MustCompile(`h[^ae]llo`)
resultMatch = pattern.Match([]byte("hcllo"))
fmt.Println(resultMatch) // true

// (...) - Группирует выражения и возвращает найденное.
pattern = regexp.MustCompile(`(hello) (world)`)
resultExec := pattern.FindStringSubmatch("hello world")
fmt.Println(resultExec) // ["hello world", "hello", "world"]

// (?:...) - Группирует выражения, но не возвращает найденное.
pattern = regexp.MustCompile(`(?:hello) (world)`)
resultExec = pattern.FindStringSubmatch("hello world")
fmt.Println(resultExec) // ["hello world", "world"]

// (?=...) - Положительная проверка вперед.
pattern = regexp.MustCompile(`hello(?=\sworld)`)
resultExec = pattern.FindStringSubmatch("hello world")
fmt.Println(resultExec) // ["hello"]

// (?!...) - Отрицательная проверка вперед.
pattern = regexp.MustCompile(`hello(?!\sworld)`)
resultExec = pattern.FindStringSubmatch("hello there")
fmt.Println(resultExec) // ["hello"]

// (?<=...) - Положительная проверка назад.
pattern = regexp.MustCompile(`(?<=hello\s)world`)
resultExec = pattern.FindStringSubmatch("hello world")
fmt.Println(resultExec) // ["world"]

// (?<!...) - Отрицательная проверка назад.
pattern = regexp.MustCompile(`(?<!hello\s)world`)
resultExec = pattern.FindStringSubmatch("goodbye world")
fmt.Println(resultExec) // ["world"]
