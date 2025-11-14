package mappers

import (
	"wells-backend/application/dtos"
	"wells-backend/domain/entities"

	"github.com/google/uuid"
)

func ToUserResponse(u *entities.UserEntity) dtos.UserResponse {
	var perms []string
	for _, p := range u.Role.Permissions {
		perms = append(perms, p.Name)
	}

	roleID := ""
	if u.Role.ID != uuid.Nil {
		roleID = u.Role.ID.String()
	}

	return dtos.UserResponse{
		ID:          u.ID.String(),
		Name:        u.Fullname,
		Email:       u.Email,
		RoleId:      roleID,
		Role:        u.Role.Name,
		Permissions: perms,
	}
}
