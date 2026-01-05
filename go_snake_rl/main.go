package main

import (
	"fmt"
	"math"
	"snake-rl/agent"
	"snake-rl/game"
	"time"
)

func main() {
	fmt.Println("Запуск обучения агента для игры в змейку...")

	game := game.NewSnakeGame()
	agent := agent.NewQLearningAgent()

	fmt.Printf("Инициализация завершена. Сеть имеет %d входов, 3 выхода (действия)\n", len(game.GetState()))

	totalEpisodes := 1000
	for eph := 0; eph < totalEpisodes; eph++ {
		// Показываем прогресс каждые 10 эпох или на первой/последней
		if eph%10 == 0 || eph == 0 || eph == totalEpisodes-1 {
			progress := float64(eph+1) / float64(totalEpisodes) * 100
			fmt.Printf("\rПрогресс: %.1f%% (%d/%d)", progress, eph+1, totalEpisodes)
		}

		startTime := time.Now()
		state := game.GetState()
		totalReward := 0.0
		stepCount := 0

		// Ограничиваем максимальное количество шагов в эпизоде для предотвращения бесконечных циклов
		maxSteps := 1000
		for !game.IsOver() && stepCount < maxSteps {
			action := agent.GetAction(state)
			reward, nextState, done := game.Step(action)

			agent.Remember(state, action, reward, nextState, done)

			// Обучение агента
			if agent.Memory.Size() > 32 { // Убедимся, что в памяти достаточно примеров
				agent.Replay(32)
			}

			state = nextState
			totalReward += reward
			stepCount++
		}

		// Уменьшаем epsilon для уменьшения исследования со временем
		agent.Epsilon = math.Max(0.01, agent.Epsilon*0.995)

		if eph%10 == 0 {
			agent.UpdateTargetNetwork()
		}

		episodeTime := time.Since(startTime)

		// Логируем только каждые 50 эпох или каждые 5% для краткости
		if eph%50 == 0 || eph == totalEpisodes-1 {
			fmt.Printf("\nЭпоха %d: Счет=%d, Награда=%.2f, Шагов=%d, Время=%.2fs, Epsilon=%.3f", 
				eph, game.GetScore(), totalReward, stepCount, episodeTime.Seconds(), agent.Epsilon)
		}

		// Сохранение весов каждые 100 эпох
		if eph%100 == 0 && eph > 0 {
			mainNetFile := fmt.Sprintf("weights/qnetwork_epoch_%d.json", eph)
			targetNetFile := fmt.Sprintf("weights/target_network_epoch_%d.json", eph)

			if err := agent.SaveWeights(mainNetFile, targetNetFile); err != nil {
				fmt.Printf("\nОшибка при сохранении весов на эпохе %d: %v\n", eph, err)
			} else {
				fmt.Printf("\nВеса сохранены на эпохе %d\n", eph)
			}
		}

		game.Reset()
	}

	fmt.Printf("\nОбучение завершено! Прогресс: 100.0%% (1000/1000)\n")

	// Сохранение финальных весов
	fmt.Println("Сохранение финальных весов...")
	if err := agent.SaveWeights("weights/final_qnetwork.json", "weights/final_target_network.json"); err != nil {
		fmt.Printf("Ошибка при сохранении финальных весов: %v\n", err)
	} else {
		fmt.Println("Финальные веса успешно сохранены")
	}

	fmt.Println("Обучение завершено!")
}