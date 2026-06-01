package services

import (
	"gorm.io/gorm"
)

type Repository[T any] struct {
	db *gorm.DB
}

func NewRepository[T any](db *gorm.DB) *Repository[T] {
	return &Repository[T]{db: db}
}

func (r *Repository[T]) Create(entity *T) error {
	return r.db.Create(entity).Error
}

func (r *Repository[T]) FindOne(filter interface{}) (*T, error) {
	var result T
	if err := r.db.Where(filter).First(&result).Error; err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *Repository[T]) FindByID(id any) (*T, error) {
	var result T
	if err := r.db.First(&result, id).Error; err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *Repository[T]) FindAll(filter interface{}) ([]T, error) {
	var results []T
	if err := r.db.Where(filter).Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

// UpdateOne updates the first record matching filter with the fields in entity.
func (r *Repository[T]) UpdateOne(filter interface{}, entity interface{}) error {
	var target T
	if err := r.db.Where(filter).First(&target).Error; err != nil {
		return err
	}
	return r.db.Model(&target).Updates(entity).Error
}

// UpdateByID updates the record with the given ID with the fields in entity.
func (r *Repository[T]) UpdateByID(id any, entity interface{}) error {
	var target T
	if err := r.db.First(&target, id).Error; err != nil {
		return err
	}
	return r.db.Model(&target).Updates(entity).Error
}

// BulkUpdate updates all records matching filter with the fields in entity.
func (r *Repository[T]) BulkUpdate(filter interface{}, entity interface{}) error {
	var zero T
	return r.db.Model(&zero).Where(filter).Updates(entity).Error
}

// DeleteByID soft-deletes the record with the given ID (requires gorm.DeletedAt field).
func (r *Repository[T]) DeleteByID(id any) error {
	var target T
	if err := r.db.First(&target, id).Error; err != nil {
		return err
	}
	return r.db.Delete(&target).Error
}
