package service

import "bms.com/pkg/domain"

type StudentService interface {
	CreateStudent(student *domain.Student) error
	GetStudents() ([]domain.Student, error)
}
