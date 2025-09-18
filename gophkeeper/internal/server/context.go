package server

// contextKey - это пользовательский тип для ключей контекста, чтобы избежать коллизий.
type contextKey string

// UserIDKey - это ключ для userID в контексте.
const UserIDKey contextKey = "userID"
