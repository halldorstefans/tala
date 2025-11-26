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

func CreateJob(w http.ResponseWriter, r *http.Request) {
	vehicleId := chi.URLParam(r, "vehicleID")
	if err := validateVehicleOwnership(vehicleId, r); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	record, errs := parseAndValidateJobData(r.Body, vehicleId)
	if len(errs) > 0 {
		http.Error(w, fmt.Sprintf("Invalid job data: %v", strings.Join(errs, "\n- ")), http.StatusBadRequest)
		return
	}

	repo := repository.NewJobRepository(db.GetDB())
	if err := repo.Create(r.Context(), &record); err != nil {
		log.Default().Println("Error creating job:", err)
		http.Error(w, fmt.Sprintf("Unable to create job: %v", err), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(record)
}

func GetJobs(w http.ResponseWriter, r *http.Request) {
	vehicleId := chi.URLParam(r, "vehicleID")
	if err := validateVehicleOwnership(vehicleId, r); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	jobRepo := repository.NewJobRepository(db.GetDB())
	jobs, err := jobRepo.GetByVehicleID(r.Context(), vehicleId)
	if err != nil {
		http.Error(w, fmt.Sprintf("Unable to get jobs: %v", err), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(jobs)
}

func GetJobByID(w http.ResponseWriter, r *http.Request) {
	vehicleId := chi.URLParam(r, "vehicleID")
	if err := validateVehicleOwnership(vehicleId, r); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	id := chi.URLParam(r, "jobID")
	repo := repository.NewJobRepository(db.GetDB())
	record, err := repo.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Unable to get job: %v", err), http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(record)
}

func UpdateJob(w http.ResponseWriter, r *http.Request) {
	vehicleId := chi.URLParam(r, "vehicleID")
	if err := validateVehicleOwnership(vehicleId, r); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	record, errs := parseAndValidateJobData(r.Body, vehicleId)
	if len(errs) > 0 {
		http.Error(w, fmt.Sprintf("Invalid job data: %v", strings.Join(errs, "\n- ")), http.StatusBadRequest)
		return
	}

	repo := repository.NewJobRepository(db.GetDB())
	if err := repo.Update(r.Context(), &record); err != nil {
		http.Error(w, fmt.Sprintf("Unable to update job: %v", err), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(record)
}

func DeleteJob(w http.ResponseWriter, r *http.Request) {
	vehicleId := chi.URLParam(r, "vehicleID")
	if err := validateVehicleOwnership(vehicleId, r); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	jobId := chi.URLParam(r, "jobID")
	repo := repository.NewJobRepository(db.GetDB())
	if err := repo.Delete(r.Context(), jobId); err != nil {
		http.Error(w, fmt.Sprintf("Unable to delete job: %v", err), http.StatusInternalServerError)
		return
	}

	if err := repo.DeleteAllJobPhotosByJobID(r.Context(), jobId); err != nil {
		log.Default().Println("Error deleting job photos from DB:", err)
	} else {
		// Delete photos from filesystem
		uploadDir := fmt.Sprintf("./uploads/%s/jobs/%s", vehicleId, jobId)
		if err := os.RemoveAll(uploadDir); err != nil {
			log.Default().Println("Error deleting job photos from filesystem:", err)
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func UploadJobPhoto(w http.ResponseWriter, r *http.Request) {
	vehicleId := chi.URLParam(r, "vehicleID")
	if err := validateVehicleOwnership(vehicleId, r); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	jobId := chi.URLParam(r, "jobID")
	jobRepo := repository.NewJobRepository(db.GetDB())
	job, err := jobRepo.GetByID(r.Context(), jobId)
	if err != nil || job.VehicleID != vehicleId {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}

	// Parse the multipart form
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Could not parse multipart form", http.StatusBadRequest)
		return
	}

	image, header, err := r.FormFile("photo")
	if err != nil {
		http.Error(w, "Could not get uploaded file", http.StatusBadRequest)
		return
	}
	defer image.Close()

	// Create uploads/jobs/ directory if it doesn't exist
	uploadDir := fmt.Sprintf("./uploads/%s/jobs/%s", vehicleId, jobId)
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		print("Error creating upload directory:", err)
		http.Error(w, "Could not create upload directory", http.StatusInternalServerError)
		return
	}

	// Create the file on disk
	fileName := fmt.Sprintf("%d_%s", time.Now().Unix(), header.Filename)
	filePath := fmt.Sprintf("%s/%s", uploadDir, fileName)

	file, err := os.Create(filePath)
	if err != nil {
		log.Default().Println("Error creating file:", err)
		http.Error(w, "Could not create file on server", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Copy the uploaded file to the server file
	if _, err := io.Copy(file, image); err != nil {
		log.Default().Println("Error saving file:", err)
		http.Error(w, "Could not save uploaded file", http.StatusInternalServerError)
		return
	}

	// Save photo record in the database
	photo := models.JobPhoto{
		JobID: jobId,
		URL:   strings.TrimLeft(filePath, "."),
	}
	if err := jobRepo.AddJobPhoto(r.Context(), &photo); err != nil {
		print("Error saving photo record:", err)
		http.Error(w, "Could not save photo record", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"photo_url": photo.URL})
}

func GetJobPhotos(w http.ResponseWriter, r *http.Request) {
	vehicleId := chi.URLParam(r, "vehicleID")
	if err := validateVehicleOwnership(vehicleId, r); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	jobId := chi.URLParam(r, "jobID")
	jobRepo := repository.NewJobRepository(db.GetDB())
	job, err := jobRepo.GetByID(r.Context(), jobId)
	if err != nil || job.VehicleID != vehicleId {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}

	photos, err := jobRepo.GetJobPhotosByJobID(r.Context(), jobId)
	if err != nil {
		http.Error(w, "Could not retrieve job photos", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(photos)
}

func DeleteJobPhoto(w http.ResponseWriter, r *http.Request) {
	vehicleId := chi.URLParam(r, "vehicleID")
	if err := validateVehicleOwnership(vehicleId, r); err != nil {
		log.Default().Println("Vehicle ownership validation failed:", err)
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	jobId := chi.URLParam(r, "jobID")
	photoId := chi.URLParam(r, "photoID")
	jobRepo := repository.NewJobRepository(db.GetDB())
	job, err := jobRepo.GetByID(r.Context(), jobId)
	if err != nil || job.VehicleID != vehicleId {
		log.Default().Println("Job not found or vehicle ID mismatch")
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}

	photoUrl := fmt.Sprintf("/uploads/%s/jobs/%s/%s", vehicleId, jobId, photoId)

	photo, err := jobRepo.GetJobPhotoByURL(r.Context(), photoUrl)
	if err != nil || photo.JobID != jobId {
		log.Default().Println("Photo not found or job ID mismatch:", err)
		http.Error(w, "Photo not found", http.StatusNotFound)
		return
	}

	if err := jobRepo.DeleteJobPhoto(r.Context(), photo.ID); err != nil {
		http.Error(w, "Could not delete job photo", http.StatusInternalServerError)
		return
	}

	// Delete the photo file from filesystem
	filePath := "." + photo.URL
	if err := os.Remove(filePath); err != nil {
		log.Default().Println("Error deleting photo file:", err)
	}

	w.WriteHeader(http.StatusNoContent)
}

func validateVehicleOwnership(vehicleID string, r *http.Request) error {
	userID, ok := auth.GetUserIDFromContext(r.Context())
	if !ok {
		return fmt.Errorf("user not logged in")
	}
	vehicleRepo := repository.NewVehicleRepository(db.GetDB())
	vehicle, err := vehicleRepo.GetByID(r.Context(), vehicleID)
	if err != nil || vehicle == nil || vehicle.OwnerID != userID {
		return fmt.Errorf("vehicle not found")
	}

	return nil
}

func parseAndValidateJobData(body io.ReadCloser, vehicleId string) (job models.Job, errs []string) {
	if err := json.NewDecoder(body).Decode(&job); err != nil {
		errs = append(errs, fmt.Sprintf("Invalid JSON: %v", err))
		return job, errs
	}

	if job.VehicleID != vehicleId {
		errs = append(errs, "Vehicle ID mismatch")
	}

	if job.Title == "" {
		errs = append(errs, "title is required")
	}

	if !job.StartDate.IsZero() && !job.CompletionDate.IsZero() {
		if job.StartDate.After(job.CompletionDate) {
			errs = append(errs, "start date cannot be after completion date")
		}
	}

	if job.Odometer < 0 {
		errs = append(errs, "odometer cannot be negative")
	}

	return job, errs
}
