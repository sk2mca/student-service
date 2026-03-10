package repository

import "bms.com/pkg/domain"

type StudentRepository interface {
	Create(student *domain.Student) error
	FindAll() ([]domain.Student, error)
}
