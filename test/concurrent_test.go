package chi_test

import (
    "net/http"
    "net/http/httptest"
    "sync"
    "testing"

    "github.com/go-chi/chi/v5"
)

func TestConcurrentRequests(t *testing.T) {
    r := chi.NewRouter()
    r.Get("/user/{id}", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte(chi.URLParam(r, "id")))
    })

    var wg sync.WaitGroup
    numRequests := 1000
    wg.Add(numRequests)

    for i := 0; i < numRequests; i++ {
        go func(id int) {
            defer wg.Done()

            req, _ := http.NewRequest("GET", "/user/"+string(id), nil)
            respRec := httptest.NewRecorder()
            r.ServeHTTP(respRec, req)

            if respRec.Body.String()!= string(id) {
                t.Errorf("Expected user ID %d, got %s", id, respRec.Body.String())
            }
        }(i)
    }

    wg.Wait()
}