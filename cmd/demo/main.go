package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-community-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "community-event", Priority: 5},
		{ID: "secondary", Action: "community-event", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Community operations: %v\n", result.Accepted)
}
