package users_transport_http

import (
	"github.com/google/uuid"
	"github.com/pchek28/TODO_APP_GOLANG/internal/core/domain"
)

type UserDTOResponse struct {
	ID          uuid.UUID `json:"id" example:"1"`
	Version     int       `json:"version" example:"1"`
	Fullname    string    `json:"full_name" example:"Ivan Ivanov"`
	Phonenumber *string   `json:"phone_number" example:"+79998887766"`
}

func userDTOFromDomain(user domain.User) UserDTOResponse {
	return UserDTOResponse{
		ID:          user.ID,
		Version:     user.Version,
		Fullname:    user.FullName,
		Phonenumber: user.PhoneNumber,
	}
}

func usersDTOFromDomains(users []domain.User) []UserDTOResponse {
	usersDTO := make([]UserDTOResponse, len(users))

	for i, user := range users {
		usersDTO[i] = userDTOFromDomain(user)
	}

	return usersDTO
}
