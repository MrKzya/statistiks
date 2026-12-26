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
	behavior := calculateBehavior(chat)
	interactions := calculateInteractions(stats, behavior)
	awards := calculateAwards(stats, activity, behavior)
	pairs := bestPairs(interactions)

	// Выводим результаты
	printChatInfo(chat, activity)
	printStats(stats, activity, behavior)
	printActivity(activity)
	printBehavior(behavior)
	printInteractions(interactions, stats.Users)
	printAwards(awards, stats.Users)
	printPairAward(pairs, stats.Users)
	printAwardRanking(awards, pairs, stats.Users)

}
