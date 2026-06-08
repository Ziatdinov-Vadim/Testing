package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}


func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"
	totalCafes := len(cafeList[city])

	// Инициализируем тестовую таблицу со структурами из ТЗ
	requests := []struct {
		count int // передаваемое значение count
		want  int // ожидаемое количество café в ответе
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: totalCafes}, // Ожидаем минимум из общего количества и 100
	}

	for _, tc := range requests {
		t.Run(fmt.Sprintf("count_%d", tc.count), func(t *testing.T) {
			url := fmt.Sprintf("/cafe?count=%d&city=%s", tc.count, city)
			req := httptest.NewRequest("GET", url, nil)
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, req)

			
			require.Equal(t, http.StatusOK, response.Code)

			
			body := strings.TrimSpace(response.Body.String())

		
			if tc.want == 0 {
				assert.Empty(t, body)
			} else {
				cafes := strings.Split(body, ",")
				assert.Len(t, cafes, tc.want)
			}
		})
	}
}

// TestCafeSearch — функция для проверки параметра search
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	// Инициализируем тестовую таблицу со структурами из ТЗ
	requests := []struct {
		search    string // передаваемое значение search 
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, tc := range requests {
		t.Run(fmt.Sprintf("search_%s", tc.search), func(t *testing.T) {
			// ТЗ: Поиск делайте в городе Москве - city=moscow
			url := fmt.Sprintf("/cafe?search=%s&city=moscow", tc.search)
			req := httptest.NewRequest("GET", url, nil)
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, req)

			// ТЗ: С помощью require.Equal() следует проверить, что запрос успешно обработан
			require.Equal(t, http.StatusOK, response.Code)

			// ТЗ: Не забывайте удалять лишний перевод строки с помощью strings.TrimSpace
			body := strings.TrimSpace(response.Body.String())

			// ТЗ: Учитывайте, что если вызвать Split() для пустой строки, то в слайсе будет один элемент
			if tc.wantCount == 0 {
				assert.Empty(t, body)
			} else {
				cafes := strings.Split(body, ",")
				assert.Len(t, cafes, tc.wantCount)

				// ТЗ: Проверить каждое название с помощью strings.Contains без учёта регистра
				for _, cafe := range cafes {
					lowerCafe := strings.ToLower(cafe)
					lowerSearch := strings.ToLower(tc.search)

					assert.Contains(t, lowerCafe, lowerSearch)
				}
			}
		})
	}
}