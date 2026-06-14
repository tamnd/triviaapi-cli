package triviaapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// --- unit tests (no network) ---

func TestGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("request carried no User-Agent")
		}
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	c := NewClient()
	c.Rate = 0

	body, err := c.Get(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "ok" {
		t.Errorf("body = %q, want %q", body, "ok")
	}
}

func TestGetRetriesOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("recovered"))
	}))
	defer srv.Close()

	c := NewClient()
	c.Rate = 0
	c.Retries = 5

	start := time.Now()
	body, err := c.Get(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "recovered" {
		t.Errorf("body = %q after retries", body)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off")
	}
}

func TestGetQuestionsDecoding(t *testing.T) {
	payload := []map[string]any{
		{
			"id":               "abc123",
			"type":             "text_choice",
			"difficulty":       "easy",
			"category":         "science",
			"tags":             []string{"biology"},
			"question":         map[string]any{"text": "What is the chemical symbol for water?"},
			"correctAnswer":    "H2O",
			"incorrectAnswers": []string{"CO2", "O2", "NaCl"},
			"isNiche":          false,
		},
	}
	raw, _ := json.Marshal(payload)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
	}))
	defer srv.Close()

	c := NewClient()
	c.BaseURL = srv.URL
	c.Rate = 0

	qs, err := c.GetQuestions(context.Background(), 1, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(qs) != 1 {
		t.Fatalf("got %d questions, want 1", len(qs))
	}
	q := qs[0]
	if q.ID != "abc123" {
		t.Errorf("ID = %q, want abc123", q.ID)
	}
	if q.Question != "What is the chemical symbol for water?" {
		t.Errorf("Question = %q, want flattened text", q.Question)
	}
	if q.CorrectAnswer != "H2O" {
		t.Errorf("CorrectAnswer = %q, want H2O", q.CorrectAnswer)
	}
	if len(q.IncorrectAnswers) != 3 {
		t.Errorf("IncorrectAnswers len = %d, want 3", len(q.IncorrectAnswers))
	}
	if q.Difficulty != "easy" {
		t.Errorf("Difficulty = %q, want easy", q.Difficulty)
	}
	if q.Category != "science" {
		t.Errorf("Category = %q, want science", q.Category)
	}
}

func TestGetCategoriesDecoding(t *testing.T) {
	payload := map[string]any{
		"science":             map[string]any{"name": "Science"},
		"arts_and_literature": map[string]any{"name": "Arts & Literature"},
	}
	raw, _ := json.Marshal(payload)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
	}))
	defer srv.Close()

	c := NewClient()
	c.BaseURL = srv.URL
	c.Rate = 0

	cats, err := c.GetCategories(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 2 {
		t.Fatalf("got %d categories, want 2", len(cats))
	}
	byID := make(map[string]string)
	for _, ci := range cats {
		byID[ci.ID] = ci.Name
	}
	if byID["science"] != "Science" {
		t.Errorf("science name = %q, want Science", byID["science"])
	}
	if byID["arts_and_literature"] != "Arts & Literature" {
		t.Errorf("arts_and_literature name = %q", byID["arts_and_literature"])
	}
}

func TestGetQuestionsQueryParams(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("[]"))
	}))
	defer srv.Close()

	c := NewClient()
	c.BaseURL = srv.URL
	c.Rate = 0

	_, err := c.GetQuestions(context.Background(), 5, "science,history", "easy")
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"limit=5", "difficulty=easy"} {
		if !searchStr(gotQuery, want) {
			t.Errorf("query %q missing %q", gotQuery, want)
		}
	}
	// categories may be URL-encoded
	if !searchStr(gotQuery, "categories=") {
		t.Errorf("query %q missing categories param", gotQuery)
	}
}

func searchStr(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
