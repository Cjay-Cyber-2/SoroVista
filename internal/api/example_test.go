package api_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/api"
)

func ExampleNewBroker() {
	broker := api.NewBroker()
	fmt.Println(broker != nil)
	// Output:
	// true
}
