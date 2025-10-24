package main

import (
	"io"
	"net/http"
	"strconv"
	"strings"
)

// Создаем мапу, в которой будет храниться информация о кафе, которые имеются в городах moscow и tula
var cafeList = map[string][]string{
	"moscow": {"Мир кофе", "Сладкоежка", "Кофе и завтраки", "Сытый студент", "Ложка и вилка"},
	"tula":   {"Пир и мир", "Красиво есть не запретишь", "Поздний завтрак"},
}

// Создаём хендлер и обрабатываем запросы по формам count, city и search
func mainHandle(w http.ResponseWriter, req *http.Request) {
	var err error

	// Если count не указан, то возвращается 25 записей
	count := 25
	// Получаем запрашиваемое количество кафе count из формы
	countStr := req.FormValue("count")
	// Если count - не пустая строка, то преобразуем его в число, обрабатываем ошибку преобразования
	if countStr != "" {
		count, err = strconv.Atoi(countStr)
		// Возвращаем ошибку со статусом StatusBadRequest в случае некорректных данных count из формы
		if err != nil {
			http.Error(w, "incorrect count", http.StatusBadRequest)
			return
		}
	}
	// Получаем запрашиваемый горрд city из формы
	city := req.FormValue("city")
	// Проверяем, есть ли в мапе запрашиваемый город. Если нет - возвращаем ошибку (как и выше, со статусом StatusBadRequest)
	cafe, ok := cafeList[city]
	if !ok {
		http.Error(w, "unknown city", http.StatusBadRequest)
		return
	}
	// Получаем из формы запрашивамое совпадение с названием кафе по параметру search и сразу проверяем его не пустое значение
	if search := req.FormValue("search"); search != "" {
		// Найденные совпадения добавим в список found
		var found []string
		// Совпадения ищем независимо от регистра в названии
		for _, v := range cafe {
			if strings.Contains(strings.ToLower(v), strings.ToLower(search)) {
				found = append(found, v)
			}
		}
		cafe = found
	}
	// Выводится максимально возможное число из списка cafe. Если count меньше длины списка, то число элементов, равное count
	count = min(count, len(cafe))
	// Названия выводим через запятую
	answer := strings.Join(cafe[:count], ",")
	io.WriteString(w, answer)
}

func main() {
	// Регистрируем хендлер для обработки заросов по пути /cafe. Запускаем сервер. Обрабатываем ошибку запуска сервера
	http.HandleFunc(`/cafe`, mainHandle)
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}
