package repository

import (
	model "github.com/danielgalindoj/school_back/internal/student/domain/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type StudentRepository interface {
	Save(student *model.Student) error
	GetLastStudentCode() (int, error)
	//Delete(student *model.Student) error

	//GetByID(idStudent string) (*model.Student, error)
}

type studentRepositoryDB struct {
	db *gorm.DB
}

func NewStudentRepository(db *gorm.DB) StudentRepository {
	return &studentRepositoryDB{db: db}
}

func (r *studentRepositoryDB) Save(student *model.Student) error {
	if student.StudentId == "" {
		student.StudentId = uuid.New().String()
	}

	result := r.db.Create(student)
	return result.Error
}
func (r *studentRepositoryDB) GetLastStudentCode() (int, error) {
	var lastCode int
	row := r.db.Raw("SELECT COALESCE(MAX(CAST(student_code AS INTEGER)), 999) FROM students").Row()
	err := row.Scan(&lastCode)
	return lastCode, err
}
