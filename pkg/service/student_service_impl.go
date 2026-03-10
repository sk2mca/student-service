package service

import (
	"bms.com/pkg/domain"
	"bms.com/pkg/repository"
)

type studentService struct {
	repo repository.StudentRepository
}

func NewStudentService(repo repository.StudentRepository) StudentService {
	return &studentService{repo: repo}
}

func (s *studentService) CreateStudent(student *domain.Student) error {
	return s.repo.Create(student)
}

func (s *studentService) GetStudents() ([]domain.Student, error) {
	return s.repo.FindAll()
}
