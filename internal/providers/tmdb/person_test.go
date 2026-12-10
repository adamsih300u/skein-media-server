package tmdb

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func personClient(t *testing.T) *Client {
	t.Helper()
	routes := map[string]string{"/search/person": "search_person.json", "/person/6384": "person.json"}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name, ok := routes[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		b, err := os.ReadFile("testdata/" + name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(b)
	}))
	t.Cleanup(srv.Close)
	return New(Options{Key: token, BaseURL: srv.URL})
}

func TestSearchPerson(t *testing.T) {
	got, err := personClient(t).SearchPerson(context.Background(), "Keanu Reeves")
	if err != nil || len(got) != 1 || got[0].ID != 6384 {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestPerson(t *testing.T) {
	p, err := personClient(t).Person(context.Background(), 6384, "en-US")
	if err != nil {
		t.Fatal(err)
	}
	if p.BirthYear() != 1964 || p.Bio == "" || p.Profile != "/abc.jpg" {
		t.Fatalf("got %+v", p)
	}
	if (Person{}).BirthYear() != 0 {
		t.Fatal("empty birthday must give 0")
	}
}
