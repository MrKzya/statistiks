package main

import "fmt"

// функция вывода информации о чате
func printChatInfo(chat Chat) {
	count := len(chat.Messages)

	fmt.Println("Название:", chat.Name)
	fmt.Println("Тип:", chat.Type)
	fmt.Println("ID:", chat.ID)
	fmt.Println("Количество записей:", count)

	if count > 0 {
		first := chat.Messages[0]
		last := chat.Messages[count-1]

		fmt.Println("Первое сообщение:", first.Date)
		fmt.Println("Последнее сообщение:", last.Date)
	}
}

// функция статистики переписки
func printStats(stats Stats) {
	fmt.Println("\nСтатистика переписки")
	fmt.Println("Всего сообщений:", stats.TotalMessages)
	fmt.Println("Всего фотографий:", stats.TotalPhotos)
	fmt.Println("Количество отправителей:", len(stats.Users))

	//кол-во сообщений каждого участника
	for _, user := range stats.Users {
		fmt.Println("\nУчастник:", user.Name)
		fmt.Println("  Сообщений:", user.Messages)
		fmt.Println("  Фотографий:", user.Photos)
	}
}
