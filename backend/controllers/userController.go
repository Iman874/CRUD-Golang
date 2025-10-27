package controllers

import (
    "backend/config"
    "backend/models"
    "encoding/json"
    "net/http"

    "github.com/gorilla/mux"
)

func GetUsers(w http.ResponseWriter, r *http.Request) {
    var users []models.User
    config.DB.Find(&users)

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(users)
}

func GetUser(w http.ResponseWriter, r *http.Request) {
    params := mux.Vars(r)
    var user models.User
    
    if err := config.DB.First(&user, params["id"]).Error; err != nil {
        w.WriteHeader(http.StatusNotFound)
        json.NewEncoder(w).Encode("User not found!")
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(user)
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
    var user models.User
    json.NewDecoder(r.Body).Decode(&user)
    
    config.DB.Create(&user)
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(user)
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
    params := mux.Vars(r)
    var user models.User
    
    if err := config.DB.First(&user, params["id"]).Error; err != nil {
        w.WriteHeader(http.StatusNotFound)
        json.NewEncoder(w).Encode("User not found!")
        return
    }

    json.NewDecoder(r.Body).Decode(&user)
    config.DB.Save(&user)
    
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(user)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
    params := mux.Vars(r)
    var user models.User
    
    if err := config.DB.First(&user, params["id"]).Error; err != nil {
        w.WriteHeader(http.StatusNotFound)
        json.NewEncoder(w).Encode("User not found!")
        return
    }

    config.DB.Delete(&user)
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode("User deleted successfully!")
}