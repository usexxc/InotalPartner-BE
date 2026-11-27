package repository

import (
	"inotal-be/internal/model"
)

// FindUsersByRoleNames mencari user yang memiliki salah satu role yang disebutkan dalam roleNames
func (r *UserRepository) FindUsersByRoleNames(roleNames []string) ([]model.User, error) {
	var users []model.User
	err := r.db.
		Joins("JOIN roles ON roles.id = users.role_id").
		Where("roles.name IN ?", roleNames).
		Preload("Role").
		Find(&users).Error
	return users, err
}
