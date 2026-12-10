package memory

import (
	"context"
	"strings"

	"github.com/dennis-dko/timepulse/internal/domain/model"
	"github.com/dennis-dko/timepulse/internal/domain/repository"
	"github.com/dennis-dko/timepulse/internal/support/apperror"
)

// RoleRepository is an in-memory repository.RoleRepository.
type RoleRepository struct {
	store *store[model.Role]
	users *UserRepository
}

// NewRoleRepository creates an in-memory role repository seeded with the
// default roles, matching what the migration does for a real database.
func NewRoleRepository(users *UserRepository) *RoleRepository {
	r := &RoleRepository{store: newStore[model.Role]("role"), users: users}

	// Register both ways so a user read can resolve its role name, matching
	// what the SQL repository gets from a join.
	if users != nil {
		users.roles = r
	}

	for _, role := range model.DefaultRoles() {
		seeded := role
		r.store.add(&seeded, func(x *model.Role, id uint) { x.ID = id })
	}

	return r
}

var _ repository.RoleRepository = (*RoleRepository)(nil)

func (r *RoleRepository) Save(_ context.Context, role *model.Role) (*model.Role, error) {
	return r.store.add(role, func(x *model.Role, id uint) { x.ID = id }), nil
}

func (r *RoleRepository) GetByID(_ context.Context, id uint) (*model.Role, error) {
	return r.store.get(id)
}

func (r *RoleRepository) GetByName(_ context.Context, name string) (*model.Role, error) {
	for _, role := range r.store.all() {
		if strings.EqualFold(role.Name, name) {
			return role, nil
		}
	}

	return nil, apperror.NotFound("role", name)
}

func (r *RoleRepository) GetAll(_ context.Context) ([]*model.Role, error) {
	return r.store.all(), nil
}

func (r *RoleRepository) Update(_ context.Context, role *model.Role) (*model.Role, error) {
	return r.store.update(role.ID, role)
}

func (r *RoleRepository) Delete(_ context.Context, id uint) error {
	return r.store.delete(id)
}

func (r *RoleRepository) CountUsers(ctx context.Context, roleID uint) (int, error) {
	if r.users == nil {
		return 0, nil
	}

	all, err := r.users.GetAll(ctx)
	if err != nil {
		return 0, err
	}

	var count int

	for _, user := range all {
		if user.RoleID == roleID {
			count++
		}
	}

	return count, nil
}
