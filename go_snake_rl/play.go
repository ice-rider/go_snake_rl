package main

import (
	"fmt"
	"os"
	"time"
	"snake-rl/agent"
	"snake-rl/game"
)

func main() {
	fmt.Println("Загрузка обученного агента для демонстрации игры...")

	// Создаем новую игру
	game := game.NewSnakeGame()
	
	// Создаем нового агента
	rlAgent := agent.NewQLearningAgent()
	
	// Загружаем веса, если они существуют
	weightFilesExist := true
	mainNetFile := "weights/final_qnetwork.json"
	targetNetFile := "weights/final_target_network.json"
	
	if _, err := os.Stat(mainNetFile); os.IsNotExist(err) {
		fmt.Printf("Файл весов %s не найден, используем случайного агента\n", mainNetFile)
		weightFilesExist = false
	} else if _, err := os.Stat(targetNetFile); os.IsNotExist(err) {
		fmt.Printf("Файл весов %s не найден, используем случайного агента\n", targetNetFile)
		weightFilesExist = false
	}
	
	if weightFilesExist {
		if err := rlAgent.LoadWeights(mainNetFile, targetNetFile); err != nil {
			fmt.Printf("Ошибка при загрузке весов: %v\n", err)
			fmt.Println("Используем случайного агента")
		} else {
			fmt.Println("Веса успешно загружены, запуск демонстрации...")
		}
	} else {
		fmt.Println("Обученный агент не найден, запуск случайного агента для сравнения")
	}
	
	// Устанавливаем epsilon в 0 для полной эксплуатации (без исследования)
	rlAgent.Epsilon = 0.0
	
	// Демонстрация игры
	fmt.Println("\nНачало демонстрации игры агента")
	fmt.Println("Нажмите Ctrl+C для остановки")
	
	episode := 0
	for episode < 10 { // Показываем 10 игр
		fmt.Printf("\n--- Игра %d ---\n", episode+1)
		
		state := game.GetState()
		totalReward := 0.0
		step := 0
		maxSteps := 1000 // Максимальное количество шагов в одной игре
		
		// Печатаем начальное состояние
		fmt.Print(game.GetGameFieldString())
		time.Sleep(500 * time.Millisecond)
		
		for !game.IsOver() && step < maxSteps {
			// Получаем действие от агента
			action := rlAgent.GetAction(state)
			
			// Выполняем шаг в игре
			reward, nextState, done := game.Step(action)
			
			// Обновляем состояние
			state = nextState
			totalReward += reward
			step++
			
			// Визуализация - печатаем поле
			fmt.Print("\033[2J\033[H") // Очистка экрана
			fmt.Printf("Агент играет - Игра %d, Шаг %d, Счет: %d\n", episode+1, step, game.GetScore())
			fmt.Print(game.GetGameFieldString())
			
			// Задержка для визуализации
			time.Sleep(100 * time.Millisecond)
		}
		
		fmt.Printf("\nИгра %d завершена: Счет=%d, Награда=%.2f, Шагов=%d\n", 
			episode+1, game.GetScore(), totalReward, step)
		
		// Сброс игры для следующей игры
		game.Reset()
		episode++
		
		time.Sleep(2 * time.Second) // Пауза между играми
	}
	
	fmt.Println("\nДемонстрация завершена!")
}