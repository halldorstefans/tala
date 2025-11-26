package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/halldorstefans/tala/internal/auth"
	"github.com/halldorstefans/tala/internal/db"
	"github.com/halldorstefans/tala/internal/models"
	"github.com/halldorstefans/tala/internal/repository"
)

func CreateVehicle(w http.ResponseWriter, r *http.Request) {
	userId, ok := auth.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "User not logged in", http.StatusForbidden)
		return
	}

	vehicle, errs := parseAndValidateVehicleData(r.Body)
	if len(errs) > 0 {
		http.Error(w, fmt.Sprintf("Invalid vehicle data: %v", strings.Join(errs, "\n- ")), http.StatusBadRequest)
		return
	}

	vehicle.OwnerID = userId

	repo := repository.NewVehicleRepository(db.GetDB())
	if err := repo.Create(r.Context(), &vehicle); err != nil {
		http.Error(w, fmt.Sprintf("Unable to create vehicle: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(vehicle)
}

func GetVehicles(w http.ResponseWriter, r *http.Request) {
	userId, ok := auth.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "User not logged in", http.StatusForbidden)
		return
	}
	repo := repository.NewVehicleRepository(db.GetDB())
	vehicles, err := repo.GetByOwnerID(r.Context(), userId)
	if err != nil {
		http.Error(w, fmt.Sprintf("Unable to get vehicles: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(vehicles)
}

func GetVehicleByID(w http.ResponseWriter, r *http.Request) {
	vehicleId := chi.URLParam(r, "vehicleID")
	userId, ok := auth.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "User not logged in", http.StatusForbidden)
		return
	}

	repo := repository.NewVehicleRepository(db.GetDB())
	vehicle, err := repo.GetByID(r.Context(), vehicleId)
	if err != nil {
		http.Error(w, fmt.Sprintf("Unable to get vehicle: %v", err), http.StatusInternalServerError)
		return
	}

	if vehicle.OwnerID != userId {
		http.Error(w, "Vehicle not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(vehicle)
}

func UpdateVehicle(w http.ResponseWriter, r *http.Request) {
	vehicleId := chi.URLParam(r, "vehicleID")
	userId, ok := auth.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "User not logged in", http.StatusForbidden)
		return
	}

	vehicle, errs := parseAndValidateVehicleData(r.Body)
	if len(errs) > 0 {
		http.Error(w, fmt.Sprintf("Invalid vehicle data: %v", strings.Join(errs, "\n- ")), http.StatusBadRequest)
		return
	}

	if vehicle.ID != vehicleId {
		http.Error(w, "Vehicle not found", http.StatusNotFound)
		return
	}

	// Ensure the vehicle belongs to the user
	repo := repository.NewVehicleRepository(db.GetDB())
	existingVehicle, err := repo.GetByID(r.Context(), vehicle.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if existingVehicle.OwnerID != userId {
		http.Error(w, "Vehicle not found", http.StatusNotFound)
		return
	}

	if err := repo.Update(r.Context(), &vehicle); err != nil {
		print("Unable to update vehicle: %v", err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(vehicle)
}

func DeleteVehicle(w http.ResponseWriter, r *http.Request) {
	vehicleId := chi.URLParam(r, "vehicleID")
	userId, ok := auth.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "User not logged in", http.StatusForbidden)
		return
	}

	// Ensure the vehicle belongs to the user
	repo := repository.NewVehicleRepository(db.GetDB())
	vehicle, err := repo.GetByID(r.Context(), vehicleId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if vehicle.OwnerID != userId {
		http.Error(w, "Vehicle not found", http.StatusNotFound)
		return
	}

	if err := repo.Delete(r.Context(), vehicleId); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	} else {
		uploadDir := fmt.Sprintf("./uploads/%s", vehicleId)
		if err := os.RemoveAll(uploadDir); err != nil {
			log.Default().Println("Error deleting vehicle uploads from filesystem:", err)
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func UploadVehicleImage(w http.ResponseWriter, r *http.Request) {
	vehicleId := chi.URLParam(r, "vehicleID")
	userId, ok := auth.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "User not logged in", http.StatusForbidden)
		return
	}

	// Verify vehicle ownership
	repo := repository.NewVehicleRepository(db.GetDB())
	vehicle, err := repo.GetByID(r.Context(), vehicleId)
	log.Default().Printf("vehicle: %+v", vehicle)
	if err != nil {
		http.Error(w, fmt.Sprintf("Unable to get vehicle: %v", err), http.StatusInternalServerError)
		return
	}
	if vehicle.OwnerID != userId {
		http.Error(w, "Vehicle not found", http.StatusNotFound)
		return
	}

	err = r.ParseMultipartForm(10 << 20)
	if err != nil {
		print("File too large: %v", err.Error())
		http.Error(w, fmt.Sprintf("File too large: %v", err), http.StatusBadRequest)
		return
	}

	image, header, err := r.FormFile("photo")
	if image == nil {
		print("No file uploaded")
		http.Error(w, "No file uploaded", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, fmt.Sprintf("Error retrieving the file: %v", err), http.StatusInternalServerError)
		return
	}
	defer image.Close()

	// Create directory for this vehicle
	uploadDir := fmt.Sprintf("./uploads/%s", vehicleId)
	err = os.MkdirAll(uploadDir, 0755)
	if err != nil {
		http.Error(w, fmt.Sprintf("Unable to create upload directory: %v", err), http.StatusInternalServerError)
		return
	}

	// Generate unique filename
	fileName := fmt.Sprintf("%d_%s", time.Now().Unix(), header.Filename)
	filePath := fmt.Sprintf("%s/%s", uploadDir, fileName)

	// Save image to local storage
	file, err := os.Create(filePath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Unable to create the file for writing: %v", err), http.StatusInternalServerError)
		return
	}
	defer file.Close()

	_, err = io.Copy(file, image)
	if err != nil {
		http.Error(w, fmt.Sprintf("Unable to save the file: %v", err), http.StatusInternalServerError)
		return
	}

	if (vehicle.PhotoURL != "") && (vehicle.PhotoURL != strings.TrimLeft(filePath, ".")) {
		// Delete old photo file
		oldPhotoPath := "." + vehicle.PhotoURL
		if err := os.Remove(oldPhotoPath); err != nil {
			log.Default().Println("Error deleting old vehicle photo:", err)
		}
	}

	vehicle.PhotoURL = strings.TrimLeft(filePath, ".")
	if err := repo.Update(r.Context(), vehicle); err != nil {
		http.Error(w, fmt.Sprintf("Unable to update vehicle with image path: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"photo_url": filePath})
}

func parseAndValidateVehicleData(body io.ReadCloser) (vehicle models.Vehicle, errs []string) {
	if err := json.NewDecoder(body).Decode(&vehicle); err != nil {
		errs = append(errs, fmt.Sprintf("Invalid JSON: %v", err))
		return vehicle, errs
	}

	if vehicle.Make == "" {
		errs = append(errs, "make is required")
	}

	if vehicle.Model == "" {
		errs = append(errs, "model is required")
	}

	if vehicle.Year < 1886 || vehicle.Year > 2100 {
		errs = append(errs, "year must be between 1886 and 2100")
	}

	if vehicle.Odometer < 0 {
		errs = append(errs, "odometer cannot be negative")
	}

	return vehicle, errs
}
