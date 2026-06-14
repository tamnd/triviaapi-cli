//go:build integration

package triviaapi

import (
	"context"
	"testing"
)

func TestIntegrationGetQuestions(t *testing.T) {
	c := NewClient()
	qs, err := c.GetQuestions(context.Background(), 3, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(qs) == 0 {
		t.Fatal("got 0 questions")
	}
	for _, q := range qs {
		if q.ID == "" {
			t.Error("question missing ID")
		}
		if q.Question == "" {
			t.Error("question text is empty")
		}
		if q.CorrectAnswer == "" {
			t.Error("correct answer is empty")
		}
	}
}

func TestIntegrationGetCategories(t *testing.T) {
	c := NewClient()
	cats, err := c.GetCategories(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) == 0 {
		t.Fatal("got 0 categories")
	}
	for _, ci := range cats {
		if ci.ID == "" {
			t.Error("category missing ID")
		}
		if ci.Name == "" {
			t.Error("category missing Name")
		}
	}
}

func TestIntegrationGetQuestionsFiltered(t *testing.T) {
	c := NewClient()
	qs, err := c.GetQuestions(context.Background(), 2, "science", "easy")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range qs {
		if q.Difficulty != "easy" {
			t.Errorf("got difficulty %q, want easy", q.Difficulty)
		}
		if q.Category != "science" {
			t.Errorf("got category %q, want science", q.Category)
		}
	}
}
