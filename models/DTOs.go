package models

type UserProfile struct {
	ID       uint   `json:"id" gorm:"primaryKey"`
	Username string `json:"username" gorm:"unique;not null"`
}

func UserToDTO(user User) UserProfile {
	return UserProfile{
		ID:       user.ID,
		Username: user.Username,
	}
}
