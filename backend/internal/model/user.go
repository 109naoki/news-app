package model

import "time"

type User struct {
	PK           string    `dynamodbav:"pk"`
	SK           string    `dynamodbav:"sk"`
	Email        string    `dynamodbav:"email"`
	DisplayName  string    `dynamodbav:"display_name"`
	AuthProvider string    `dynamodbav:"auth_provider"` // "email" or "google"
	CreatedAt    time.Time `dynamodbav:"created_at"`
	UpdatedAt    time.Time `dynamodbav:"updated_at"`
}

func NewUser(cognitoSub, email, displayName, authProvider string) *User {
	now := time.Now()
	return &User{
		PK:           "USER#" + cognitoSub,
		SK:           "PROFILE",
		Email:        email,
		DisplayName:  displayName,
		AuthProvider: authProvider,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func (u *User) CognitoSub() string {
	if len(u.PK) > 5 {
		return u.PK[5:] // Remove "USER#" prefix
	}
	return ""
}
