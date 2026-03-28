package main

import (
	"net/mail"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// HTML Handlers

func HandleListContacts(c *fiber.Ctx) error {
	contacts, err := GetAllContacts()
	if err != nil {
		return c.Status(500).SendString("Failed to load contacts")
	}
	flash := c.Query("flash")
	return c.Render("index", fiber.Map{
		"Contacts": contacts,
		"Flash":    flash,
	}, "layout")
}

func HandleNewContact(c *fiber.Ctx) error {
	return c.Render("new", fiber.Map{}, "layout")
}

func HandleCreateContact(c *fiber.Ctx) error {
	name := strings.TrimSpace(c.FormValue("name"))
	email := strings.TrimSpace(c.FormValue("email"))
	phone := strings.TrimSpace(c.FormValue("phone"))
	notes := strings.TrimSpace(c.FormValue("notes"))

	errors := validateContact(name, email)
	if len(errors) > 0 {
		return c.Render("new", fiber.Map{
			"Errors": errors,
			"Name":   name,
			"Email":  email,
			"Phone":  phone,
			"Notes":  notes,
		}, "layout")
	}

	_, err := CreateContact(name, email, phone, notes)
	if err != nil {
		return c.Status(500).SendString("Failed to create contact")
	}

	return c.Redirect("/?flash=Contact+created+successfully")
}

func HandleShowContact(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).SendString("Invalid ID")
	}

	contact, err := GetContact(id)
	if err != nil {
		return c.Status(404).SendString("Contact not found")
	}

	flash := c.Query("flash")
	return c.Render("show", fiber.Map{
		"Contact": contact,
		"Flash":   flash,
	}, "layout")
}

func HandleEditContact(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).SendString("Invalid ID")
	}

	contact, err := GetContact(id)
	if err != nil {
		return c.Status(404).SendString("Contact not found")
	}

	return c.Render("edit", fiber.Map{
		"Contact": contact,
	}, "layout")
}

func HandleUpdateContact(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).SendString("Invalid ID")
	}

	name := strings.TrimSpace(c.FormValue("name"))
	email := strings.TrimSpace(c.FormValue("email"))
	phone := strings.TrimSpace(c.FormValue("phone"))
	notes := strings.TrimSpace(c.FormValue("notes"))

	errors := validateContact(name, email)
	if len(errors) > 0 {
		return c.Render("edit", fiber.Map{
			"Contact": &Contact{ID: id, Name: name, Email: email, Phone: phone, Notes: notes},
			"Errors":  errors,
		}, "layout")
	}

	_, err = UpdateContact(id, name, email, phone, notes)
	if err != nil {
		return c.Status(500).SendString("Failed to update contact")
	}

	return c.Redirect("/contacts/" + strconv.Itoa(id) + "?flash=Contact+updated+successfully")
}

func HandleDeleteContact(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).SendString("Invalid ID")
	}

	if err := DeleteContact(id); err != nil {
		return c.Status(500).SendString("Failed to delete contact")
	}

	return c.Redirect("/?flash=Contact+deleted+successfully")
}

// API Handlers

func HandleAPIListContacts(c *fiber.Ctx) error {
	contacts, err := GetAllContacts()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to load contacts"})
	}
	if contacts == nil {
		contacts = []Contact{}
	}
	return c.JSON(contacts)
}

func HandleAPICreateContact(c *fiber.Ctx) error {
	var input struct {
		Name  string `json:"name"`
		Email string `json:"email"`
		Phone string `json:"phone"`
		Notes string `json:"notes"`
	}
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.TrimSpace(input.Email)

	errors := validateContact(input.Name, input.Email)
	if len(errors) > 0 {
		return c.Status(422).JSON(fiber.Map{"errors": errors})
	}

	contact, err := CreateContact(input.Name, input.Email, strings.TrimSpace(input.Phone), strings.TrimSpace(input.Notes))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create contact"})
	}

	return c.Status(201).JSON(contact)
}

func HandleAPIGetContact(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid ID"})
	}

	contact, err := GetContact(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Contact not found"})
	}

	return c.JSON(contact)
}

func HandleAPIUpdateContact(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid ID"})
	}

	var input struct {
		Name  string `json:"name"`
		Email string `json:"email"`
		Phone string `json:"phone"`
		Notes string `json:"notes"`
	}
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.TrimSpace(input.Email)

	errors := validateContact(input.Name, input.Email)
	if len(errors) > 0 {
		return c.Status(422).JSON(fiber.Map{"errors": errors})
	}

	contact, err := UpdateContact(id, input.Name, input.Email, strings.TrimSpace(input.Phone), strings.TrimSpace(input.Notes))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update contact"})
	}

	return c.JSON(contact)
}

func HandleAPIDeleteContact(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid ID"})
	}

	if err := DeleteContact(id); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to delete contact"})
	}

	return c.SendStatus(204)
}

// Health Check

func HandleHealthCheck(c *fiber.Ctx) error {
	if err := PingDB(); err != nil {
		return c.Status(503).JSON(fiber.Map{"status": "error", "message": "Database unreachable"})
	}
	return c.JSON(fiber.Map{"status": "ok"})
}

// Validation

func validateContact(name, email string) []string {
	var errs []string
	if name == "" {
		errs = append(errs, "Name is required")
	}
	if email == "" {
		errs = append(errs, "Email is required")
	} else if _, err := mail.ParseAddress(email); err != nil {
		errs = append(errs, "Email must be a valid email address")
	}
	return errs
}
