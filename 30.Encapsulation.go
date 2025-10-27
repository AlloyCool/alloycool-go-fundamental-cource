// ========== Go Encapsulation ==========

// Инкапсуляция в Go достигается через использование приватных и публичных полей,
// а также методов, которые обеспечивают доступ к этим данным и контролируют логику их изменения.

// Принципы инкапсуляции:
// - Приватные поля защищены от доступа из внешнего кода (имя поля начинается с маленькой буквы).
// - Публичные методы (с заглавной буквы) обеспечивают интерфейс для взаимодействия с этими полями.
// - Методы могут быть использованы для добавления дополнительной логики, например, проверки значений.


// ========== Пример использования ==========

package main

import "fmt"

// Структура Account с приватными полями
type Account struct {
	balance float64 // Приватное поле
}

// Геттер для баланса
func (a *Account) GetBalance() float64 {
	return a.balance
}

// Сеттер для баланса с проверкой (инкапсуляция логики)
func (a *Account) Deposit(amount float64) {
	if amount > 0 {
		a.balance += amount
	} else {
		fmt.Println("Deposit amount must be positive")
	}
}

// Метод для снятия средств с проверкой
func (a *Account) Withdraw(amount float64) {
	if amount > 0 && amount <= a.balance {
		a.balance -= amount
	} else {
		fmt.Println("Invalid withdrawal amount")
	}
}

// Метод для создания нового аккаунта с начальным балансом
func NewAccount(initialBalance float64) *Account {
	return &Account{balance: initialBalance}
}

func main() {
	// Создаем новый аккаунт с начальным балансом 100
	account := NewAccount(100)

	// Получаем текущий баланс через геттер
	fmt.Println("Initial Balance:", account.GetBalance())

	// Депозит через метод
	account.Deposit(50)
	fmt.Println("Balance after deposit:", account.GetBalance())

	// Попытка сделать отрицательный депозит
	account.Deposit(-20)

	// Снятие средств
	account.Withdraw(30)
	fmt.Println("Balance after withdrawal:", account.GetBalance())

	// Попытка снять больше, чем есть на счету
	account.Withdraw(200)
	fmt.Println("Final Balance:", account.GetBalance())
}
