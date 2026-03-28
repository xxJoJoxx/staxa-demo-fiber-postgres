package main

import "log"

func Seed() error {
	count, err := CountContacts()
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	contacts := []struct {
		Name, Email, Phone, Notes string
	}{
		{"Alice Johnson", "alice@example.com", "555-0101", "Met at the Go meetup. Works on distributed systems."},
		{"Bob Smith", "bob@example.com", "555-0102", "Frontend developer. Interested in WASM projects."},
		{"Carol Williams", "carol@example.com", "555-0103", "DevOps lead at Acme Corp. Great contact for infrastructure questions."},
	}

	for _, c := range contacts {
		_, err := CreateContact(c.Name, c.Email, c.Phone, c.Notes)
		if err != nil {
			return err
		}
	}

	log.Println("Seeded 3 sample contacts")
	return nil
}
