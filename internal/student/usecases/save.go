package usecases

import (
	"fmt"
	"strconv"

	"github.com/danielgalindoj/school_back/internal/student/adapter/repository"
	model "github.com/danielgalindoj/school_back/internal/student/domain/model"
)

type StudentService struct {
	repository repository.StudentRepository
}

func NewStudentService(repository repository.StudentRepository) *StudentService {
	return &StudentService{repository}
}

func (s *StudentService) Save(student *model.Student) error {
	// Si el código no viene definido, se genera automáticamente
	if student.StudentCode == "" {
		fmt.Println("entroo")
		lastCode, err := s.repository.GetLastStudentCode()
		fmt.Println("Último código de estudiante:", lastCode)
		if err != nil {
			return fmt.Errorf("no se pudo obtener el último código de estudiante: %v", err)
		}

		nextCode := 1000 // valor inicial
		if lastCode >= 1000 {
			nextCode = lastCode + 1
		}

		student.StudentCode = strconv.Itoa(nextCode)
	}

	return s.repository.Save(student)
}
