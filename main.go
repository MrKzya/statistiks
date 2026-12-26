package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

// Запуск программы с указанными аргументами
func run(args []string) int {
	config, err := parseFlags(args)
	if err == flag.ErrHelp {
		return 0
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	if config.Version {
		fmt.Println("statistiks", version)
		return 0
	}

	// Загружаем переписку
	chat, err := loadChat(config.Input)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка загрузки переписки:", err)
		return 1
	}

	// Фильтруем сообщения по датам
	chat, err = filterByDate(chat, config.From, config.To)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	// Собираем статистику
	stats := calculateStats(chat)

	var user *UserStats
	if config.User != "" {
		user, err = findUser(stats, config.User)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if user.ID == "" {
			fmt.Fprintln(os.Stderr, "у участника нет ID")
			return 1
		}
		fmt.Println("Участник:", awardUserName(user.ID, stats.Users))
	}

	// Диалоги и победителей определяем по всей переписке за период
	activity := calculateActivity(chat)
	behavior := calculateBehavior(chat)
	interactions := calculateInteractions(stats, behavior)
	awards := calculateAwards(stats, activity, behavior)
	pairs := bestPairs(interactions)

	full := !config.Awards && !config.Activity && !config.Behavior
	if user != nil {
		interactions = userInteractions(interactions, user.ID)
		pairs = userInteractions(pairs, user.ID)
		awards = userAwards(awards, user.ID)
	}

	if full {
		if user == nil {
			printChatInfo(chat, activity)
			config.printStats(stats, activity, behavior)
		} else {
			config.printParticipant(user, stats, activity, behavior)
		}
	}

	if full || config.Activity {
		if user != nil {
			activity = calculateUserActivity(chat, user.ID)
		}
		config.printActivity(activity)
	}

	if full || config.Behavior {
		if user == nil {
			printBehavior(behavior)
		} else if !full {
			fmt.Println("\nПоведенческая статистика")
			config.printParticipantBehavior(user.ID, behavior, stats.Users)
		}
		config.printInteractions(interactions, stats.Users)
	}

	if full || config.Awards {
		printAwards(awards, stats.Users)
		printPairAward(pairs, stats.Users)
		config.printAwardRanking(awards, pairs, stats.Users)
	}

	return 0
}
