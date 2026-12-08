package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-energy-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.Execute([]analyticsengine.Command{
		{ID: "primary", Action: "meter-reading", Priority: 5},
		{ID: "secondary", Action: "meter-reading", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Energy operations: %v\n", result.Accepted)
}
