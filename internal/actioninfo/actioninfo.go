
package actioninfo

import (
	"log"
	// Удаляем "os"
)

// DataParser интерфейс для парсинга данных и формирования информации.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info обрабатывает слайс строк с данными, используя предоставленный DataParser,
// и выводит полученную информацию в лог.
func Info(dataset []string, dp DataParser) {
	for _, datastring := range dataset {
		// Шаг 1: Парсинг данных
		err := dp.Parse(datastring)
		if err != nil {
			log.Printf("Ошибка парсинга данных '%s': %v\n", datastring, err)
			continue
		}
		
		// Шаг 2: Формирование информации
		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Ошибка формирования информации: %v\n", err)
			continue
		}
		
		// Шаг 3: Вывод результата
		log.Println(info)
	}
}