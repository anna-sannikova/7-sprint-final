// main_test.go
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

	testCases := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: len(cafeList["moscow"])},
	}

	for _, tc := range testCases {
		url := "/cafe?city=moscow&count=" + strconv.Itoa(tc.count)
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code,
			"для count=%d ожидаем статус 200 OK", tc.count)

		body := strings.TrimSpace(response.Body.String())

		var cafeCount int
		if body == "" {
			cafeCount = 0
		} else {
			cafes := strings.Split(body, ",")
			cafeCount = len(cafes)
		}

		assert.Equal(t, tc.want, cafeCount,
			"для count=%d ожидаем %d кафе, получено %d", tc.count, tc.want, cafeCount)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	testCases := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, tc := range testCases {
		url := "/cafe?city=moscow&search=" + tc.search
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code,
			"для search=%s ожидаем статус 200 OK", tc.search)

		body := strings.TrimSpace(response.Body.String())

		var foundCafes []string
		if body != "" {
			foundCafes = strings.Split(body, ",")
		}

		assert.Equal(t, tc.wantCount, len(foundCafes),
			"для search=%s ожидаем %d кафе, получено %d",
			tc.search, tc.wantCount, len(foundCafes))

		searchLower := strings.ToLower(tc.search)
		for _, cafe := range foundCafes {
			cafeLower := strings.ToLower(cafe)
			assert.True(t, strings.Contains(cafeLower, searchLower),
				"кафе '%s' не содержит подстроку '%s'", cafe, tc.search)
		}
	}
}
