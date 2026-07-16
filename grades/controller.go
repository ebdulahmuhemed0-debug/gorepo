package grades

import (
	"strconv"
	"github.com/gofiber/fiber/v3"
)

func GetAllGrades(c fiber.Ctx) error {
	return c.Status(fiber.StatusOK).JSON(GradesDB)
}

func GetGradeByID(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID format"})
	}

	for _, grade := range GradesDB {
		if grade.ID == id {
			return c.Status(fiber.StatusOK).JSON(grade)
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Grade not found"})
}

func CreateGrade(c fiber.Ctx) error {
	var newGrade Grade
	if err := c.Bind().Body(&newGrade); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if newGrade.StudentID <= 0 || newGrade.Subject == "" || newGrade.Score < 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Grade data is incomplete or invalid"})
	}

	newGrade.ID = CurrentID
	CurrentID++
	GradesDB = append(GradesDB, newGrade)

	return c.Status(fiber.StatusCreated).JSON(newGrade)
}

func UpdateGrade(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID format"})
	}

	var updatedData Grade
	if err := c.Bind().Body(&updatedData); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if updatedData.StudentID <= 0 || updatedData.Subject == "" || updatedData.Score < 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Updated data is invalid"})
	}

	for i, grade := range GradesDB {
		if grade.ID == id {
			updatedData.ID = id
			GradesDB[i] = updatedData
			return c.Status(fiber.StatusOK).JSON(updatedData)
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Grade not found"})
}

func DeleteGrade(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID format"})
	}

	for i, grade := range GradesDB {
		if grade.ID == id {
			GradesDB = append(GradesDB[:i], GradesDB[i+1:]...)
			return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Grade deleted successfully"})
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Grade not found"})
}

func GetGradesByStudentID(c fiber.Ctx) error {
	studentID, err := strconv.Atoi(c.Params("studentId"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid StudentID format"})
	}

	var studentGrades []Grade
	for _, grade := range GradesDB {
		if grade.StudentID == studentID {
			studentGrades = append(studentGrades, grade)
		}
	}

	return c.Status(fiber.StatusOK).JSON(studentGrades)
}