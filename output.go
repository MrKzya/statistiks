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

// функция вывода сттистики
func printStats(stats Stats) {
	fmt.Println("\nСтатистика переписки")
	fmt.Println("Количество отправителей:", len(stats.Users))

	printCounters(stats.Counters)

	// статистика каждого чатерса
	for _, user := range stats.Users {
		fmt.Println("\nУчастник:", user.Name)
		printCounters(user.Counters)
	}
}

// счетчики сообщений и вложений
func printCounters(c Counters) {
	fmt.Println("Сообщений:", c.Messages)
	fmt.Println("Фотографий:", c.Photos)
	fmt.Println("Стикеров:", c.Stickers)
	fmt.Println("Видео:", c.Videos)
	fmt.Println("Кружочков:", c.Circles)
	fmt.Println("Голосовых:", c.Voice)
	fmt.Println("Аудиозаписей:", c.Audio)
	fmt.Println("GIF:", c.Animations)
	fmt.Println("Документов:", c.Documents)
	fmt.Println("Прочих вложений:", c.Other)

	// Продолжительность в секундах
	fmt.Println("Длительность голосовых:", c.VoiceSeconds)
	fmt.Println("Длительность кружочков:", c.CircleSeconds)

	// Переводим байты в мебибайты
	fmt.Printf("Размер вложений: %.2f МиБ\n", float64(c.Bytes)/(1024*1024))
}
