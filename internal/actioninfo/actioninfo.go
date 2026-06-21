package actioninfo

import (
	"fmt"
	"log"
)

// DataParser определяет интерфейс для типов, которые умеют
// парсить строку с данными и возвращать информацию о действии.
type DataParser interface {
	// TODO: добавить методы
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info обрабатывает слайс строк с данными и выводит информацию
// о каждой тренировке или прогулке.
func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			log.Println("ошибка парсинга:", err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Println("ошибка парсинга информации:", err)
			continue
		}
		fmt.Println(info)
	}
}
