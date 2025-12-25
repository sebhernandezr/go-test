package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

// var dataCache = make(map[string]any)
//
// func FetchData(urls []string) {
// 	for _, url := range urls {
// 		go func(u string) {
// 			res, err := http.Get(u)
// 			if err != nil {
// 				fmt.Printf("Error: url=%s, err=%v\n", u, err)
// 				return
// 			}
//
// 			var result any
// 			json.NewDecoder(res.Body).Decode(&result)
//
// 			dataCache[u] = result
//
// 			fmt.Printf("Success: url=%s\n", u)
// 		}(url)
// 	}
// }

var (
	dataCache = make(map[string]any)
	mu        sync.Mutex
)

func FetchData(urls []string) {
	var wg sync.WaitGroup

	for _, url := range urls {
		wg.Add(1)

		go func(u string) {
			defer wg.Done()

			resp, err := http.Get(u)
			if err != nil {
				fmt.Printf("Error: url=%s, err=%v\n", u, err)
				return
			}
			defer resp.Body.Close()

			var result any
			if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
				fmt.Printf("Error: url=%s, err=%v\n", u, err)
				return
			}

			mu.Lock()
			dataCache[u] = result
			mu.Unlock()

			fmt.Printf("Success: url=%s\n", u)
		}(url)
	}

	wg.Wait()
}

// type Result struct {
// 	URL  string
// 	Data any
// 	Err  error
// }
//
// var httpClient = &http.Client{
// 	Timeout: 10 * time.Second,
// }
//
// func FetchData(urls []string) map[string]any {
// 	ch := make(chan Result, len(urls))
// 	results := make(map[string]any)
//
// 	for _, url := range urls {
// 		go func(u string) {
// 			res, err := httpClient.Get(u)
// 			if err != nil {
// 				ch <- Result{URL: u, Err: err}
// 				return
// 			}
// 			defer res.Body.Close()
//
// 			var data any
// 			if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
// 				ch <- Result{URL: u, Err: err}
// 				return
// 			}
//
// 			ch <- Result{URL: u, Data: data}
// 		}(url)
// 	}
//
// 	for range urls {
// 		res := <-ch
// 		if res.Err != nil {
// 			fmt.Printf("Error: url=%s, err=%v\n", res.URL, res.Err)
// 		} else {
// 			fmt.Printf("Success: url=%s\n", res.URL)
// 			results[res.URL] = res.Data
// 		}
// 	}
//
// 	return results
// }

func main() {
	urls := []string{
		"https://jsonplaceholder.typicode.com/todos/1",
		"https://jsonplaceholder.typicode.com/posts/1",
		"https://jsonplaceholder.typicode.com/users/1",
		"https://bad-url.com",
	}
	fmt.Println("Initiating concurrent requests...")
	FetchData(urls)
	// time.Sleep(1 * time.Second)
	fmt.Println("All processes done. Cache size:", len(dataCache))
}
