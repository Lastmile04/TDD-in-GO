package Context

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type SpyStore struct {
	response string
	t        *testing.T
}

func (s *SpyStore) Fetch(ctx context.Context) (string, error) {
	data := make(chan string, 1)

	go func() {
		var result string
		// iterates over runes (c) of s.response
		for _, c := range s.response {
			select {
			// each time checks if ctx is canceled
			case <-ctx.Done():
				log.Println("spy store got canceled")
				return
			// if ctx isn't canceled then simply appends string(c) to result
			// with 10ms delay simulating slow work
			default:
				time.Sleep(10 * time.Millisecond)
				result += string(c)
			}
		}
		data <- result
	}()

	// whichever happens first wins
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case res := <-data:
		return res, nil
	}
}

// we create a response write spy that implements the http.Reponse writer interface
// since http.ResponseWriter is an interface with those exact three methods:
// Header(), Write() and WriteHeader()
// so go treat *SpyResponseWriter as an http.ResponseWriter

// we satisfied the interface and then ServeHTTP did the rest by calling what was needed
type SpyResponseWriter struct {
	written bool
}

func (s *SpyResponseWriter) Header() http.Header {
	s.written = true
	return http.Header{}
}

func (s *SpyResponseWriter) Write([]byte) (int, error) {
	s.written = true
	return 0, errors.New("not implemented")
}

func (s *SpyResponseWriter) WriteHeader(statusCode int) {
	s.written = true
}

func TestServer(t *testing.T) {
	t.Run("return data from store", func(t *testing.T) {
		data := "hello, world"
		store := &SpyStore{response: data, t: t}
		svr := Server(store)

		req := httptest.NewRequest(http.MethodGet, "/", nil)
		res := httptest.NewRecorder()

		svr.ServeHTTP(res, req)

		if res.Body.String() != data {
			t.Errorf(`got "%s" want "%s"`, res.Body.String(), data)
		}
	})

	t.Run("tells store to cancel work if request is cancelled", func(t *testing.T) {
		data := "hello, world"
		store := &SpyStore{response: data, t: t}
		svr := Server(store)

		req := httptest.NewRequest(http.MethodGet, "/", nil)

		// getting the cancelling context and the method associated with it to cancel the request
		cancellingCtx, cancel := context.WithCancel(req.Context())
		// waiting 5ms before cancelling the request
		time.AfterFunc(5*time.Millisecond, cancel)
		// updating req variable with a new request body with it's cancelling context
		req = req.WithContext(cancellingCtx)
		// response is the spy sturct
		res := &SpyResponseWriter{}

		svr.ServeHTTP(res, req)

		if res.written {
			t.Errorf("a response should not have been written")
		}
	})
}
