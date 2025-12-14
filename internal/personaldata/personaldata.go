package personaldata

import (
    "fmt"
)

// Структура для хранения персональных данных
type Personal struct {
    Name   string
    Weight float64 // Вес в килограммах
    Height float64 // Рост в метрах
}

// Метод для печати информации о персоне
func (p Personal) Print() {
    fmt.Printf("Имя: %s\n", p.Name)
    fmt.Printf("Вес: %.2f кг.\n", p.Weight) // Форматируем вес с двумя знаками после запятой и добавляем единицу измерения
    fmt.Printf("Рост: %.2f м.\n", p.Height) // Форматируем рост с двумя знаками после запятой и добавляем единицу измерения
}

