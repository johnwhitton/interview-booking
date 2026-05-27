package main

import "fmt"

func main() {
	store := NewStore()

	booking, err := store.BookFlight("CIR100", "Jane Doe", 1)
	if err != nil {
		fmt.Println("booking failed:", err)
		return
	}

	fmt.Printf("booking confirmed: %+v\n", booking)
}
