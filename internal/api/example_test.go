package api_test

import (
	"fmt"
	"net/http"

	"github.com/sorotrail/sorovista/internal/api"
)

func ExampleBucketQueryFromRequest() {
	req, err := http.NewRequest(http.MethodGet, "/api/events/buckets?interval=1h&limit=50", nil)
	if err != nil {
		panic(err)
	}

	q, err := api.BucketQueryFromRequest(req)
	if err != nil {
		fmt.Println("err:", err)
		return
	}

	fmt.Printf("interval: %s, limit: %d\n", q.Interval, q.Limit)
	// Output:
	// interval: 1h0m0s, limit: 50
}
