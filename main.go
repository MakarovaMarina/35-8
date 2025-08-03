package main

import (
	"fmt"
	"math/rand"
	"net"
	"time"
)

// Список Go-поговорок
var proverbs = []string{
	"Don't communicate by sharing memory, share memory by communicating.",
	"Concurrency is not parallelism.",
	"Channels orchestrate; mutexes serialize.",
	"The bigger the interface, the weaker the abstraction.",
	"Make the zero value useful.",
	"interface{} says nothing.",
	"Gofmt's style is no one's favorite, yet gofmt is everyone's favorite.",
	"A little copying is better than a little dependency.",
	"Syscall must always be guarded with build tags.",
	"Cgo must always be guarded with build tags.",
	"With the unsafe package there are no guarantees.",
	"Cgo is not Go.",
	"Cgo must always be guarded with build tags.",
	"Clear is better than clever.",
	"Reflection is never clear.",
}

func handleClient(conn net.Conn) {
	defer conn.Close()

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for {
		proverb := proverbs[r.Intn(len(proverbs))]
		fmt.Fprintf(conn, "%s\n", proverb)
		time.Sleep(3 * time.Second)
	}
}

func main() {
	listener, err := net.Listen("tcp", ":6000")
	if err != nil {
		fmt.Println("Ошибка запуска сервера:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Сервер запущен на порту 6000. Ожидание подключений...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Ошибка подключения:", err)
			continue
		}
		go handleClient(conn)
	}
}
