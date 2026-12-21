package api_test

import (
	"fmt"
	"net/http"

	"github.com/sorotrail/sorovista/internal/api"
)

func ExampleBucketQueryFromRequest() {
	req, err := http.NewRequest(http.MethodGet, "/api/events/buckets?interval=1h&from=2024-01-01T00:00:00Z&to=2024-01-02T00:00:00Z", nil)
	if err != nil {
		panic(err)
	}

	q, err := api.BucketQueryFromRequest(req)
	if err != nil {
		fmt.Println("err:", err)
		return
	}

	fmt.Printf("interval: %s\n", q.Interval)
	// Output:
	// interval: 1h0m0s
}
