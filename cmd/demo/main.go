package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-human-resources-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "workplace-event", Priority: 5},
		{ID: "secondary", Action: "workplace-event", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("People operations: %v\n", result.Accepted)
}
