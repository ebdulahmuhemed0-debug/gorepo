package students

import (
	"strconv"
	"github.com/gofiber/fiber/v3"
)

func GetAllStudents(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(StudentsDB)
}

func GetStudentByID(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID format"})
	}

	for _, student := range StudentsDB {
		if student.ID == id {
			return c.Status(fiber.StatusOK).JSON(student)
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Student not found"})
}

func CreateStudent(c fiber.Ctx) error {
	var newStudent Student
	if err := c.Bind().Body(&newStudent); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request "})
	}

	if newStudent.Name == "" || newStudent.Age <= 0 || newStudent.Grade == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "All fields (name, age, grade) are required and must be valid"})
	}

	newStudent.ID = CurrentID
	CurrentID++
	StudentsDB = append(StudentsDB, newStudent)

	return c.Status(fiber.StatusCreated).JSON(newStudent)
}

func UpdateStudent(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID format"})
	}

	var updatedData Student
	if err := c.Bind().Body(&updatedData); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if updatedData.Name == "" || updatedData.Age <= 0 || updatedData.Grade == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Updated data is invalid"})
	}

	for i, student := range StudentsDB {
		if student.ID == id {
			updatedData.ID = id
			StudentsDB[i] = updatedData
			return c.Status(fiber.StatusOK).JSON(updatedData)
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Student not found"})
}

func DeleteStudent(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID format"})
	}

	for i, student := range StudentsDB {
		if student.ID == id {
			StudentsDB = append(StudentsDB[:i], StudentsDB[i+1:]...)
			return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Student deleted successfully"})
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Student not found"})
}