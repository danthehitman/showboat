package model

// User is an account permitted to sign in. Being a user grants identity only,
// never administrator or repository permissions.
type User struct{ Email string }
