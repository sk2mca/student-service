package repository

import (
	"bms.com/pkg/domain"

	"gorm.io/gorm"
)

type studentRepository struct {
	db *gorm.DB
}

func NewStudentRepository(db *gorm.DB) StudentRepository {
	return &studentRepository{db: db}
}

func (r *studentRepository) Create(s *domain.Student) error {
	return r.db.Create(s).Error
}

func (r *studentRepository) FindAll() ([]domain.Student, error) {
	var students []domain.Student
	err := r.db.Find(&students).Error
	return students, err
}
