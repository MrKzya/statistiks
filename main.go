package main

import "fmt"

func main() {
	// загрузка переписки
	chat, err := loadChat("data/result.json")
	if err != nil {
		fmt.Println("Ошибка загрузки переписки:", err)
		return
	}

	// инфа о переписке
	printChatInfo(chat)

	// Подсчет статистики
	stats := calculateStats(chat)

	// вывод статистики
	printStats(stats)
}
