// Ниже — полный код, который можно вставить в файл main.go и запустить 
// (go run main.go). Это не полноценный сетевой сервер, а минимальная, 
// но рабочая демонстрация: есть map комнат, в каждой комнате slice 
// пользователей, struct для сущностей и interface для отправки сообщений.
//  В примере есть две реализации Sender: WSClient (эмулированный) и BotClient. 
//  Код показывает создание комнаты, добавление/удаление пользователей и рассылку 
//  сообщений с безопасной конкурентной работой.



package main

import (
    "fmt"
    "log"
    "sync"
    "time"
)

// Sender — интерфейс для отправки сообщений любому клиенту
type Sender interface {
    SendMessage(msg string) error
    ID() string
}

// User — структура пользователя
type User struct {
    ID   string
    Name string
    S    Sender
}

// Room — структура комнаты: имя, срез пользователей и мьютекс
type Room struct {
    Name  string
    Users []User
    mux   sync.RWMutex
}

// rooms — глобальный реестр комнат: map[name]*Room
var rooms = struct {
    m map[string]*Room
    sync.RWMutex
}{m: make(map[string]*Room)}

// GetOrCreateRoom возвращает комнату по имени или создаёт новую
func GetOrCreateRoom(name string) *Room {
    rooms.RLock()
    r, ok := rooms.m[name]
    rooms.RUnlock()
    if ok {
        return r
    }

    rooms.Lock()
    defer rooms.Unlock()
    // двойная проверка на случай гонки
    if r, ok = rooms.m[name]; ok {
        return r
    }
    r = &Room{Name: name}
    rooms.m[name] = r
    return r
}

// AddUser добавляет пользователя в комнату (без дубликатов по ID)
func (r *Room) AddUser(u User) {
    r.mux.Lock()
    defer r.mux.Unlock()

    for _, existing := range r.Users {
        if existing.ID == u.ID {
            return
        }
    }
    r.Users = append(r.Users, u)
    log.Printf("Room %s: user %s joined\n", r.Name, u.Name)
}

// RemoveUser удаляет пользователя по ID
func (r *Room) RemoveUser(userID string) {
    r.mux.Lock()
    defer r.mux.Unlock()

    for i, u := range r.Users {
        if u.ID == userID {
            // удаляем элемент из среза
            r.Users = append(r.Users[:i], r.Users[i+1:]...)
            log.Printf("Room %s: user %s left\n", r.Name, u.Name)
            return
        }
    }
}

// Broadcast рассылает сообщение всем пользователям комнаты, кроме отправителя
func (r *Room) Broadcast(senderID, msg string) {
    r.mux.RLock()
    usersCopy := make([]User, len(r.Users))
    copy(usersCopy, r.Users)
    r.mux.RUnlock()

    for _, u := range usersCopy {
        if u.ID == senderID {
            continue
        }
        if err := u.S.SendMessage(fmt.Sprintf("[%s] %s", r.Name, msg)); err != nil {
            log.Printf("failed to send to %s: %v\n", u.Name, err)
        }
    }
}

// --- Примеры реализаций Sender ---

// WSClient — эмуляция вебсокета: хранит канал, который читает "клиент"
type WSClient struct {
    id      string
    Name    string
    msgChan chan string
    closed  chan struct{}
}

func NewWSClient(id, name string) *WSClient {
    c := &WSClient{
        id:      id,
        Name:    name,
        msgChan: make(chan string, 10),
        closed:  make(chan struct{}),
    }
    // Запускаем горутину, имитирующую клиент: читает и печатает сообщения
    go func() {
        for {
            select {
            case m := <-c.msgChan:
                log.Printf("WSClient %s received: %s\n", c.Name, m)
            case <-c.closed:
                return
            }
        }
    }()
    return c
}

func (w *WSClient) SendMessage(msg string) error {
    // не блокируемся при переполнении буфера
    select {
    case w.msgChan <- msg:
        return nil
    default:
        return fmt.Errorf("message buffer full for %s", w.Name)
    }
}

func (w *WSClient) ID() string { return w.id }

func (w *WSClient) Close() {
    close(w.closed)
    close(w.msgChan)
}

// BotClient — простой бот, который логирует сообщения
type BotClient struct {
    id   string
    Name string
}

func (b *BotClient) SendMessage(msg string) error {
    log.Printf("Bot %s got: %s\n", b.Name, msg)
    return nil
}

func (b *BotClient) ID() string { return b.id }

// --- Демонстрация использования ---

func main() {
    // Создаём комнату
    room := GetOrCreateRoom("general")

    // Создаём клиентов (реальные бы были вебсокеты/HTTP клиентов)
    aliceWS := NewWSClient("u1", "Alice")
    bobWS := NewWSClient("u2", "Bob")
    bot := &BotClient{id: "bot1", Name: "EchoBot"}

    // Оборачиваем их в User (struct + interface)
    alice := User{ID: "u1", Name: "Alice", S: aliceWS}
    bob := User{ID: "u2", Name: "Bob", S: bobWS}
    echo := User{ID: "bot1", Name: "EchoBot", S: bot}

    // Добавляем пользователей в комнату (slice append внутри)
    room.AddUser(alice)
    room.AddUser(bob)
    room.AddUser(echo)

    // Броадкаст от Alice
    room.Broadcast("u1", "Hello, everyone!")

    // Подождём немного, чтобы сообщения вывелись
    time.Sleep(200 * time.Millisecond)

    // Bot отправит ответ
    room.Broadcast("bot1", "I am a bot and I echo back.")

    time.Sleep(200 * time.Millisecond)

    // Удалим Боба
    room.RemoveUser("u2")

    // Alice снова пишет
    room.Broadcast("u1", "Where did Bob go?")

    time.Sleep(200 * time.Millisecond)

    // Закрываем эмулированные ws-клиенты
    aliceWS.Close()
    bobWS.Close()

    // Показ структуры rooms (map)
    listRooms()
}

// listRooms печатает текущее состояние глобального реестра
func listRooms() {
    rooms.RLock()
    defer rooms.RUnlock()
    log.Println("=== Rooms snapshot ===")
    for name, r := range rooms.m {
        r.mux.RLock()
        names := make([]string, 0, len(r.Users))
        for _, u := range r.Users {
            names = append(names, u.Name)
        }
        r.mux.RUnlock()
        log.Printf("Room %s: users=%v\n", name, names)
    }
}
