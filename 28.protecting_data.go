// ========== Go Protecting Data ==========

// Защита данных в Go — это важный аспект безопасности, включающий в себя шифрование, хэширование, 
// управление доступом и другие практики, направленные на обеспечение конфиденциальности, целостности и 
// доступности данных. В Go можно использовать стандартные пакеты для работы с криптографией и безопасным 
// хранением данных.

// Основные моменты:
// - Шифрование данных для обеспечения конфиденциальности.
// - Хэширование данных для их целостности и безопасности.
// - Использование безопасных хранилищ для данных, таких как секреты и ключи.
// - Работа с внешними библиотеками для более сложных алгоритмов шифрования.

// ========== Пример использования ==========

package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
)

// 1. Шифрование данных с использованием AES
// Функция для шифрования строки с использованием AES
func encryptData(plainText string, key []byte) (string, error) {
	// Создаем блок-шифратор для алгоритма AES
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	// Дополняем текст до нужной длины (AES блок 16 байт)
	plainTextBytes := []byte(plainText)
	blockSize := block.BlockSize()
	padding := blockSize - len(plainTextBytes)%blockSize
	plainTextBytes = append(plainTextBytes, make([]byte, padding)...)

	// Создаем вектор инициализации (IV)
	iv := make([]byte, blockSize)

	// Создаем новый поток шифрования
	stream := cipher.NewCFBEncrypter(block, iv)

	// Шифруем данные
	cipherText := make([]byte, len(plainTextBytes))
	stream.XORKeyStream(cipherText, plainTextBytes)

	// Возвращаем зашифрованную строку в виде hex
	return hex.EncodeToString(cipherText), nil
}

// 2. Хэширование данных с использованием SHA-256
// Функция для хэширования строки с использованием SHA-256
func hashData(data string) string {
	hash := sha256.New()
	hash.Write([]byte(data))
	return hex.EncodeToString(hash.Sum(nil))
}

func main() {
	// Пример использования шифрования
	secretKey := []byte("mysecretpassword1234") // Должен быть 16, 24 или 32 байта для AES
	plainText := "This is a secret message."

	// Шифруем данные
	cipherText, err := encryptData(plainText, secretKey)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Encrypted Data:", cipherText)

	// Пример использования хэширования
	message := "This is some data to hash."
	hashedMessage := hashData(message)
	fmt.Println("Hashed Data:", hashedMessage)
}
