package main

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var db *pgxpool.Pool

type Contact struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func InitDB(databaseURL string) error {
	var err error
	db, err = pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		return err
	}
	return db.Ping(context.Background())
}

func CloseDB() {
	if db != nil {
		db.Close()
	}
}

func GetAllContacts() ([]Contact, error) {
	rows, err := db.Query(context.Background(),
		"SELECT id, name, email, phone, notes, created_at, updated_at FROM contacts ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var contacts []Contact
	for rows.Next() {
		var c Contact
		err := rows.Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.Notes, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		contacts = append(contacts, c)
	}
	return contacts, nil
}

func GetContact(id int) (*Contact, error) {
	var c Contact
	err := db.QueryRow(context.Background(),
		"SELECT id, name, email, phone, notes, created_at, updated_at FROM contacts WHERE id = $1", id).
		Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.Notes, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func CreateContact(name, email, phone, notes string) (*Contact, error) {
	var c Contact
	err := db.QueryRow(context.Background(),
		`INSERT INTO contacts (name, email, phone, notes) VALUES ($1, $2, $3, $4)
		 RETURNING id, name, email, phone, notes, created_at, updated_at`,
		name, email, phone, notes).
		Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.Notes, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func UpdateContact(id int, name, email, phone, notes string) (*Contact, error) {
	var c Contact
	err := db.QueryRow(context.Background(),
		`UPDATE contacts SET name = $1, email = $2, phone = $3, notes = $4, updated_at = NOW()
		 WHERE id = $5
		 RETURNING id, name, email, phone, notes, created_at, updated_at`,
		name, email, phone, notes, id).
		Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.Notes, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func DeleteContact(id int) error {
	_, err := db.Exec(context.Background(), "DELETE FROM contacts WHERE id = $1", id)
	return err
}

func CountContacts() (int, error) {
	var count int
	err := db.QueryRow(context.Background(), "SELECT COUNT(*) FROM contacts").Scan(&count)
	return count, err
}

func PingDB() error {
	return db.Ping(context.Background())
}
