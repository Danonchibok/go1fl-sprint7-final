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
		// пока сравнивать не будем, а просто выведем ответы
		// удалите потом этот вывод
		fmt.Println(response.Body.String())
	}
}

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request    string
		StatusCode int
		message    string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}

	for _, request := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", request.request, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, request.StatusCode, response.Code)
		assert.Equal(t, request.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeCount(t *testing.T) {
	requests := []struct {
		city  string
		count int
		want  int
	}{
		{"moscow", 0, 0},
		{"moscow", 1, 1},
		{"tula", 2, 2},
		{"tula", 100, 100},
	}

	handler := http.HandlerFunc(mainHandle)

	for _, request := range requests {
		response := httptest.NewRecorder()
		requestString := fmt.Sprintf("/cafe?city=%s&count=%d", request.city, request.count)
		req := httptest.NewRequest("GET", requestString, nil)

		handler.ServeHTTP(response, req)

		var responseCafeCount int
		bodyString := strings.TrimSpace(response.Body.String())
		if bodyString != "" {
			responseCafeCount = len(strings.Split(bodyString, ","))
		} else {
			responseCafeCount = 0
		}

		actualCafeCount := len(cafeList[request.city])
		if actualCafeCount < request.want {
			request.want = actualCafeCount
		}

		require.Equal(t, http.StatusOK, response.Code)
		assert.Equal(t, request.want, responseCafeCount)
	}
}

func TestCafeSearch(t *testing.T) {
	requests := []struct {
		search string
		want   int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	handler := http.HandlerFunc(mainHandle)

	for _, request := range requests {
		response := httptest.NewRecorder()
		requestString := fmt.Sprintf("/cafe?search=%s&city=moscow", request.search)
		req := httptest.NewRequest("GET", requestString, nil)

		handler.ServeHTTP(response, req)

		var responseCafeCount int
		var isAllCafeContainsSearchString bool = true
		bodyString := strings.TrimSpace(response.Body.String())
		if bodyString != "" {
			cafeSlice := strings.Split(bodyString, ",")
			responseCafeCount = len(cafeSlice)

			for _, cafe := range cafeSlice {
				if !strings.Contains(strings.ToLower(cafe), strings.ToLower(request.search)) {
					isAllCafeContainsSearchString = false
					break
				}
			}
		} else {
			responseCafeCount = 0
		}

		require.Equal(t, http.StatusOK, response.Code)

		assert.Equal(t, request.want, responseCafeCount)
		assert.Equal(t, true, isAllCafeContainsSearchString)

	}
}
