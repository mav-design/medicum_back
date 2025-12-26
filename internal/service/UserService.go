package UserServise

import (
	APIHelper "big_project/pkg/utils"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var users = map[int]*User{
	1: {
		ID:        1,
		Login:     "Leonid",
		Password:  "pass",
		CreatedAt: time.Now(),
	},
	2: {
		ID:        2,
		Login:     "Olga",
		Password:  "Strong_Pass",
		CreatedAt: time.Now(),
	},
}
var nextUserID = 3

type User struct {
	ID        int       `json:"id"`
	Login     string    `json:"login"`
	Password  string    `json:"password"`
	CreatedAt time.Time `json:"created_at"`
}

func Authenticate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		APIHelper.SendError(w, http.StatusMethodNotAllowed, "method not allowed")
	}

	reqUser := User{
		Login: "",
	}
	if err := json.NewDecoder(r.Body).Decode(&reqUser); err != nil {
		APIHelper.SendError(w, http.StatusBadRequest, "Invalid data")
	}

	for _, u := range users {

		if reqUser.Password == u.Password && reqUser.Login == u.Login {
			APIHelper.SendSuccess(w, u.Login)
		}
	}
	if reqUser.ID == -1 {
		APIHelper.SendError(w, http.StatusMethodNotAllowed, "unauthorized")
	}
}
func GetUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		APIHelper.SendError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	userList := make([]*User, 0, len(users))
	for _, user := range users {
		userList = append(userList, user)
	}
	APIHelper.SendSuccess(w, userList)
}
func GetUsersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		APIHelper.SendError(w, http.StatusMethodNotAllowed, "Only GET allowed")
		return
	}

	userList := make([]*User, 0, len(users))
	for _, user := range users {
		userList = append(userList, user)
	}

	APIHelper.SendSuccess(w, userList)
}
func GetUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		APIHelper.SendError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	idStr := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		APIHelper.SendError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	user, exists := users[id]
	if !exists {
		APIHelper.SendError(w, http.StatusNotFound, "user not found")
		return
	}
	APIHelper.SendSuccess(w, user)

}
func CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		APIHelper.SendError(w, http.StatusMethodNotAllowed, "Only POST allowed")
		return
	}

	var user User

	// Парсим JSON из тела запроса
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		APIHelper.SendError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// Валидация
	if user.Login == "" || user.Password == "" {
		APIHelper.SendError(w, http.StatusBadRequest, "Name and Email are required")
		return
	}

	// Создаем пользователя
	user.ID = nextUserID
	user.CreatedAt = time.Now()
	users[nextUserID] = &user
	nextUserID++

	APIHelper.SendSuccess(w, user)
}
