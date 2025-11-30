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

func TestCafeNegativeParameters(t *testing.T) {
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
	tests := []struct {
		name      string
		count     int
		city      string
		wantCount int
	}{
		{
			name:      "count=0 - не возвращается ни одного кафе",
			count:     0,
			city:      "moscow",
			wantCount: 0,
		},
		{
			name:      "count=1 - возвращается одно кафе",
			count:     1,
			city:      "moscow",
			wantCount: 1,
		},
		{
			name:      "count=2 - возвращается два кафе",
			count:     2,
			city:      "moscow",
			wantCount: 2,
		},
		{
			name:      "count=100 - возвращается минимум из общего количества кафе и 100",
			count:     100,
			city:      "moscow",
			wantCount: len(cafeList["moscow"]),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest("GET", "/cafe", nil)
			require.NoError(t, err)

			q := req.URL.Query()
			q.Add("city", tt.city)
			q.Add("count", strconv.Itoa(tt.count))
			req.URL.RawQuery = q.Encode()

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(mainHandle)
			handler.ServeHTTP(rr, req)

			require.Equal(t, http.StatusOK, rr.Code)

			response := strings.TrimSpace(rr.Body.String())

			var cafes []string
			if response != "" {
				cafes = strings.Split(response, ",")
			} else {
				cafes = []string{}
			}

			require.Equal(t, tt.wantCount, len(cafes))
		})
	}
}

func TestCafeSearch(t *testing.T) {
	tests := []struct {
		name      string
		search    string
		wantCount int
	}{
		{
			name:      "search=фасоль - не возвращается ни одного кафе",
			search:    "фасоль",
			wantCount: 0,
		},
		{
			name:      "search=кофе - возвращается два кафе",
			search:    "кофе",
			wantCount: 2,
		},
		{
			name:      "search=вилка - возвращается одно кафе",
			search:    "вилка",
			wantCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest("GET", "/cafe", nil)
			require.NoError(t, err)

			q := req.URL.Query()
			q.Add("city", "moscow")
			q.Add("search", tt.search)
			req.URL.RawQuery = q.Encode()

			rr := httptest.NewRecorder()
			handler := http.HandlerFunc(mainHandle)
			handler.ServeHTTP(rr, req)

			require.Equal(t, http.StatusOK, rr.Code)

			response := strings.TrimSpace(rr.Body.String())

			var cafes []string
			if response != "" {
				cafes = strings.Split(response, ",")
			} else {
				cafes = []string{}
			}

			require.Equal(t, tt.wantCount, len(cafes))

			searchLower := strings.ToLower(tt.search)
			for _, cafe := range cafes {
				cafeLower := strings.ToLower(cafe)
				require.True(t, strings.Contains(cafeLower, searchLower),
					"cafe '%s' does not contain search string '%s'", cafe, tt.search)
			}
		})
	}
}
