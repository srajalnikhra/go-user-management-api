package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

type User struct {
	ID        int    `json:"id"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	DOB       string `json:"dob,omitempty"`
}

var users []User

func home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Server Running")
}

func createUser(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodPost {

		var user User

		if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if user.FirstName == "" ||
			user.LastName == "" ||
			user.Email == "" ||
			user.Phone == "" {
			http.Error(w, "All required fields must be provided", http.StatusBadRequest)
			return
		}

		for _, u := range users {

			if u.ID == user.ID {
				http.Error(w, "User ID already exists", http.StatusBadRequest)
				return
			}

			if u.Email == user.Email {
				http.Error(w, "Email already exists", http.StatusBadRequest)
				return
			}
		}

		users = append(users, user)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(user)

		return
	}

	if r.Method == http.MethodGet {

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(users)

		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func getUser(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Path[len("/users/"):]

	userID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	for _, user := range users {

		if user.ID == userID {

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(user)
			return
		}
	}

	http.Error(w, "User not found", http.StatusNotFound)
}

func userByID(w http.ResponseWriter, r *http.Request) {

	if r.Method == http.MethodGet {
		getUser(w, r)
		return
	}

	if r.Method == http.MethodPut {
		editUser(w, r)
		return
	}

	if r.Method == http.MethodDelete {
		deleteUser(w, r)
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func editUser(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Path[len("/users/"):]

	userID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var updatedUser User

	if err := json.NewDecoder(r.Body).Decode(&updatedUser); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if updatedUser.FirstName == "" ||
		updatedUser.LastName == "" ||
		updatedUser.Email == "" ||
		updatedUser.Phone == "" {
		http.Error(w, "All required fields must be provided", http.StatusBadRequest)
		return
	}

	for _, u := range users {
		if u.Email == updatedUser.Email && u.ID != userID {
			http.Error(w, "Email already exists", http.StatusBadRequest)
			return
		}
	}

	for i, user := range users {

		if user.ID == userID {

			updatedUser.ID = userID
			users[i] = updatedUser

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(updatedUser)
			return
		}
	}

	http.Error(w, "User not found", http.StatusNotFound)
}

func deleteUser(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Path[len("/users/"):]

	userID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	for i, user := range users {

		if user.ID == userID {

			users = append(users[:i], users[i+1:]...)

			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "User not found", http.StatusNotFound)
}

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/users", createUser)
	http.HandleFunc("/users/", userByID)

	fmt.Println("Server started on :8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println(err)
	}
}