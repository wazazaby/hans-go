package hans_test

import (
	"context"
	"errors"
	"fmt"

	hans "github.com/wazazaby/hans-go"
)

// The examples that call the API are compiled but not run.

func Example() {
	client := hans.NewClient()

	volcanoes, err := client.MonitoredVolcanoes(context.Background())
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, v := range volcanoes {
		if v.ColorCode.Rank() >= hans.Orange.Rank() {
			fmt.Println(v.Name, v.AlertLevel, v.ColorCode, v.Sent)
		}
	}
}

func ExampleClient_NewestNotice() {
	client := hans.NewClient()

	// Kilauea.
	notice, err := client.NewestNotice(context.Background(), "332010")
	if errors.Is(err, hans.ErrNotFound) {
		fmt.Println("no notice was ever sent about it")
		return
	}
	for _, section := range notice.Sections {
		fmt.Println(section.Name, section.Synopsis)
	}
}

func ExampleColorCode_Rank() {
	fmt.Println(hans.Green.Rank(), hans.Red.Rank(), hans.UnassignedColor.Rank())
	// Output: 0 3 -1
}
