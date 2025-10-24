package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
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

		require.Equal(t, v.status, response.Code)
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

		require.Equal(t, http.StatusOK, response.Code)
	}
}
func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count int
		city  string
		want  int
	}{
		{0, "moscow", 0},
		{1, "moscow", 1},
		{2, "moscow", 2},
		{100, "moscow", len(cafeList["moscow"])},
		{0, "tula", 0},
		{1, "tula", 1},
		{2, "tula", 2},
		{100, "tula", len(cafeList["tula"])},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/cafe?count="+strconv.Itoa(v.count)+"&city="+v.city, nil)

		handler.ServeHTTP(response, req)
		answer := strings.TrimSpace(response.Body.String())
		f := func(r rune) bool {
			return r >= 'a'
		}
		if strings.ContainsFunc(answer, f) {
			assert.Equal(t, v.want, len(strings.Split(answer, ",")))
			require.Equal(t, http.StatusOK, response.Code)
		} else {
			assert.Equal(t, v.want, len(answer))
		}
	}
}
func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/cafe?city=moscow&search="+v.search, nil)

		handler.ServeHTTP(response, req)
		answer := strings.TrimSpace(response.Body.String())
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
