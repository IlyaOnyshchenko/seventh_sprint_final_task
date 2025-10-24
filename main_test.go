package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Пишем функции тестирования негативных сценариев (некорректные запросы, города не из списка, некорректное число кафе)
func TestCafeNegative(t *testing.T) {
	// Регистрируем хендлер
	handler := http.HandlerFunc(mainHandle)
	// Создаём список структур для хранения неправильных запросов
	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	// Проходимся по списку из структур запросов
	for _, v := range requests {
		// С помощью функции NewRecorder() пакета net/http/httptest создаём имитатор ответов от сервера
		response := httptest.NewRecorder()
		// Из этого же параметра получаем значение GET-параметра в переменную req
		req := httptest.NewRequest("GET", v.request, nil)
		// Вызываем метод ServeHTTP для обработки запроса и формирования ответа от сервера
		handler.ServeHTTP(response, req)
		// Функцией автотестирования Equal пакета require проверяем соответствие ответа сервера тому,
		// что мы задали в списке структур на конкретный запрос
		require.Equal(t, v.status, response.Code)
		// Функцией assert проверяем ожидаемое сообщение тому, что задан в структуре, убирая символ переноса строки в теле ответа
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

// Функция тестирования ответов сервера с кодом 200 на корректные запросы
func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	// Создаём список структур корректных запросов к серверу
	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	// Проходимся по списку, вызываем метод формирования ответа на запрос и проверяем на соответствие
	// ожидаемый ответ и полученный в результате тестирования
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)
	}
}

// Функция тестирования вводимого количества кафе
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	// Создаём список структур, поля которых содержат вводимое число, город, в котором имеются кафе и ожидаемое число выведенных кафе
	requests := []struct {
		count string // Значения, посылаемые по форме, внутри GET-параметра метода NewRequest должны быть строкой.
		// Поэтому count представим в виде строки, чтобы избежать лишних преобразований
		city string
		want int
	}{
		{"0", "moscow", 0}, // При нулевом вводимом значении должна выводиться пустая строка
		{"1", "moscow", 1},
		{"2", "moscow", 2},
		{"100", "moscow", len(cafeList["moscow"])}, // Если вводится число, превышающее количество кафе в списке cafeList,
		// то вывод должен быть не более количества кафе, хранящемся в списке
		{"0", "tula", 0},
		{"1", "tula", 1},
		{"2", "tula", 2},
		{"100", "tula", len(cafeList["tula"])},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		// Получаем значение GET-параметров из формы, подставляя из таблицы
		req := httptest.NewRequest("GET", "/cafe?count="+v.count+"&city="+v.city, nil)

		handler.ServeHTTP(response, req)
		answer := strings.TrimSpace(response.Body.String())
		// Для распознания ответа будем использовать функцию strings.ContainsFunc(string, f)
		// Сначала мы проверяем, что запрос содержит символы Unicode от a и выше. Для этого создаём такую функцию проверки
		f := func(r rune) bool {
			return r >= 'a'
		}
		// На не пустой запрос обрабатываем его и считаем количество кафе, выведенных на экран.
		if strings.ContainsFunc(answer, f) {
			// Даже если вывелось одно кафе, то длина слайса len(strings.Split(answer, ",")) будет равна 1
			assert.Equal(t, v.want, len(strings.Split(answer, ",")))
			require.Equal(t, http.StatusOK, response.Code)
		} else {
			// Если кафе в списке нет, то ожидаем пустую строку. Длина пустой строки - 0. Это и проверяем
			assert.Equal(t, v.want, len(answer))
		}
	}
}

// Функция проверки соответствия количества найденных кафе из запроса количеству имеющихся в списке
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	// Создаём список из структур
	requests := []struct {
		search    string // Передаваемое значение search
		wantCount int    // Ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}
	// Перебираем список. Согласно ТЗ, ищем соответствия в Москве, что и указываем в GET-параметре
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/cafe?city=moscow&search="+v.search, nil)

		handler.ServeHTTP(response, req)
		answer := strings.TrimSpace(response.Body.String())
		// Используем ту же функцию, что и выше, для обработки пустых ответов
		f := func(r rune) bool {
			return r >= 'a'
		}
		if strings.ContainsFunc(answer, f) {
			assert.Equal(t, v.wantCount, len(strings.Split(answer, ",")))
			assert.True(t, true, strings.Contains(strings.ToLower(v.search), strings.ToLower(answer)))
		} else {
			assert.Equal(t, v.wantCount, len(answer))
		}
		require.Equal(t, http.StatusOK, response.Code)
	}
}
