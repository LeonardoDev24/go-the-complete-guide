package user

type Admin struct {
	User     // Anonymous embedding, like  inheritance
	email    string
	password string
}
