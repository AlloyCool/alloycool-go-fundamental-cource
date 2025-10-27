// ========== Go File System Methods ==========

// os.Create(filename)       - Создаёт новый файл, если файла не существует (перезаписывает).
// os.Open(filename)         - Открывает файл только для чтения.
// os.OpenFile(filename, os.O_RDWR, perm) - Открывает файл с настройками чтения/записи.
// os.ReadFile(filename)     - Читает содержимое файла в []byte (ioutil.ReadFile тоже работает).
// os.WriteFile(filename, data, perm) - Записывает []byte в файл (создаёт файл, если его нет).
// os.Remove(filename)       - Удаляет файл.
// os.Mkdir(dirname, perm)   - Создаёт новую директорию.
// os.MkdirAll(path, perm)   - Создаёт директорию и все родительские директории (если их нет).
// os.RemoveAll(path)        - Удаляет директорию и все её содержимое рекурсивно.
// os.Rename(oldName, newName) - Переименовывает или перемещает файл/директорию.
// filepath.Abs(path)        - Возвращает абсолютный путь.
// filepath.Base(path)       - Возвращает базовое имя файла.
// filepath.Dir(path)        - Возвращает директорию пути.
// filepath.Ext(path)        - Возвращает расширение файла.
// filepath.Join(elem...)    - Объединяет элементы пути в один путь.
// filepath.Walk(dir, func)  - Обходит файловую систему рекурсивно.

// ========== Пример использования ==========

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	// Создание файла
	file, err := os.Create("example.txt")
	if err != nil {
		fmt.Println("Error creating file:", err)
		return
	}
	defer file.Close()
	fmt.Println("File created:", file.Name())

	// Запись в файл
	content := []byte("Hello, Go File System!")
	err = os.WriteFile("example.txt", content, 0644)
	if err != nil {
		fmt.Println("Error writing to file:", err)
		return
	}
	fmt.Println("Content written to file.")

	// Чтение из файла
	readContent, err := os.ReadFile("example.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}
	fmt.Println("Read from file:", string(readContent))

	// Переименование файла
	err = os.Rename("example.txt", "renamed_example.txt")
	if err != nil {
		fmt.Println("Error renaming file:", err)
		return
	}
	fmt.Println("File renamed.")

	// Создание директории
	err = os.Mkdir("example_dir", 0755)
	if err != nil {
		fmt.Println("Error creating directory:", err)
		return
	}
	fmt.Println("Directory created.")

	// Обход файлов в директории
	err = filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		fmt.Printf("Visited: %s (isDir: %t)\n", path, info.IsDir())
		return nil
	})
	if err != nil {
		fmt.Println("Error walking the path:", err)
	}

	// Удаление файла
	err = os.Remove("renamed_example.txt")
	if err != nil {
		fmt.Println("Error deleting file:", err)
		return
	}
	fmt.Println("File deleted.")

	// Удаление директории
	err = os.RemoveAll("example_dir")
	if err != nil {
		fmt.Println("Error deleting directory:", err)
		return
	}
	fmt.Println("Directory deleted.")
}
