package main

import "fmt"

func main() {
	// загрузка переписки
	chat, err := loadChat("data/result.json")
	if err != nil {
		fmt.Println("Ошибка загрузки переписки:", err)
		return
	}

	// Собираем статистику
	stats := calculateStats(chat)
	activity := calculateActivity(chat)

	// Выводим результаты
	printChatInfo(chat, activity)
	printStats(stats, activity)
	printActivity(activity)

}
