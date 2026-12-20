package model

type UserList struct {
	Users      []User  `json:"users"`
	Total      *int    `json:"total"`
	NextCursor *string `json:"next_cursor"`
}

type CreateUserInput struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name,omitzero"`
	Role        Role   `json:"role,omitzero"`
}

type UpdateUserInput struct {
	Email       *string `json:"email,omitzero"`
	DisplayName *string `json:"display_name,omitzero"`
	Role        *Role   `json:"role,omitzero"`
	Password    *string `json:"password,omitzero"`
}

func usersDeclarations() []declaration {
	return []declaration{
		typeOf(UserList{}),
		typeOf(CreateUserInput{}),
		typeOf(UpdateUserInput{}),
	}
}
