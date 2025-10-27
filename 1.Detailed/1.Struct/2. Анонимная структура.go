package main

import (
    "fmt"
)

// Интерфейс: любой, кто умеет говорить
type Speaker interface {
    Speak() string
}

// Структура человека
type Human struct {
    Name string
}

func (h Human) Speak() string {
    return fmt.Sprintf("Привет, я человек по имени %s", h.Name)
}

// Структура бота
type Bot struct {
    ID string
}

func (b Bot) Speak() string {
    return fmt.Sprintf("010101... Я бот #%s", b.ID)
}

func main() {
    // Срез всех говорящих
    speakers := []Speaker{
        Human{Name: "Алиса"},
        Bot{ID: "42"},
        Human{Name: "Боб"},
    }

    // Перебираем и вызываем метод Speak()
    for _, s := range speakers {
        fmt.Println(s.Speak())
    }

   
}
