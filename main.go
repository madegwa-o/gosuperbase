package main

import (
	"fmt"
	"log"

	"github.com/supabase-community/supabase-go"
)

func main() {
	client, err := supabase.NewClient(
		"https://rmakxwoqsdkfwvnksiqf.supabase.co",
		"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJzdXBhYmFzZSIsInJlZiI6InJtYWt4d29xc2RrZnd2bmtzaXFmIiwicm9sZSI6ImFub24iLCJpYXQiOjE3NjMxMjUwNzIsImV4cCI6MjA3ODcwMTA3Mn0.aXyEjwyc3TDfcaPnspsEnUULDMHEw2eTfEkkE84n-ic",
		&supabase.ClientOptions{},
	)
	if err != nil {
		log.Fatal("Failed to initialize client:", err)
	}

	// Query example
	data, count, err := client.
		From("countries").
		Select("*", "exact", false).
		Execute()

	if err != nil {
		log.Fatal("Query failed:", err)
	}

	fmt.Println("Data:", string(data))
	fmt.Println("Count:", count)
}
