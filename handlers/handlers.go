package handlers

import (
	"context"
	"encoding/json"
	"image-processing-service/auth"
	"image-processing-service/db/dbgen"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type AuthRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string `json:"token"`
}

type AuthHandler struct {
	Q *dbgen.Queries
}

type ImageHandler struct {
	Q         *dbgen.Queries
	TaskQueue chan func()
}

func (h *AuthHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var authRequest AuthRequest

	ctxwt, cancelwt := context.WithTimeout(context.Background(), time.Second*15)
	defer cancelwt()
	err := json.NewDecoder(r.Body).Decode(&authRequest)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	token, err := auth.Login(ctxwt, h.Q, authRequest.Username, authRequest.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"token": token})
}

func (h *AuthHandler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	var authRequest AuthRequest
	ctxwt, cancelwt := context.WithTimeout(context.Background(), time.Second*15)
	defer cancelwt()
	err := json.NewDecoder(r.Body).Decode(&authRequest)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	user, err := auth.Register(ctxwt, h.Q, authRequest.Username, authRequest.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	safeResponse := struct {
		ID       int32  `json:"id"`
		Username string `json:"username"`
	}{
		ID:       user.ID,
		Username: user.Username,
	}
	json.NewEncoder(w).Encode(safeResponse)
}

func (h *ImageHandler) HandleUpload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 100*1024*1024)
	err := r.ParseMultipartForm(50 << 20)
	if err != nil {
		http.Error(w, "file too big", http.StatusBadRequest)
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		http.Error(w, "Failed to get images", http.StatusBadRequest)
		return
	}
	defer file.Close()

	buff := make([]byte, 512)
	if _, err = file.Read(buff); err != nil {
		http.Error(w, "Failed to read file", http.StatusInternalServerError)
		return
	}

	fileType := http.DetectContentType(buff)
	if fileType != "image/jpeg" && fileType != "image/png" && fileType != "image/webp" {
		http.Error(w, "Can only JPG PNG WEBP", http.StatusUnsupportedMediaType)
		return
	}

	if _, err := file.Seek(0, 0); err != nil {
		http.Error(w, "Failed to seek file", http.StatusInternalServerError)
		return
	}

	os.MkdirAll("uploads", os.ModePerm)

	ext := filepath.Ext(header.Filename)
	uniqueName := uuid.New().String() + ext
	savePath := filepath.Join("uploads", uniqueName)

	dst, err := os.Create(savePath)
	if err != nil {
		http.Error(w, "Failed to save file on server", http.StatusInternalServerError)
		return
	}
	defer func(dst *os.File) {
		err := dst.Close()
		if err != nil {
			log.Printf("ERROR: Failed to close file on server: %v", err)
		}
	}(dst)

	_, err = io.Copy(dst, file)
	if err != nil {
		http.Error(w, "Failed to save file on server", http.StatusInternalServerError)
		return
	}

	rawUserID := r.Context().Value(UserIDKey)
	userId, ok := rawUserID.(int32)
	if !ok {
		log.Printf("Server Error: userID is not int 32")
		http.Error(w, "Server Error: userID is not int 32", http.StatusInternalServerError)
		return
	}
	arg := dbgen.CreateImageParams{
		UserID:   pgtype.Int4{Int32: userId, Valid: true},
		Filename: header.Filename,
		Filepath: savePath,
	}
	imageRecord, err := h.Q.CreateImage(r.Context(), arg)
	if err != nil {
		http.Error(w, "Failed to save file on server", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(imageRecord)
}

func (h *ImageHandler) HandleGetIMages(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	rawUserID := r.Context().Value(UserIDKey)
	userId, ok := rawUserID.(int32)
	if !ok {
		log.Printf("Server Error: userID is not int 32")
		http.Error(w, "Server Error: userID is not int 32", http.StatusInternalServerError)
		return
	}

	arg := dbgen.GetImageParams{
		ID:     int32(id),
		UserID: pgtype.Int4{Int32: userId, Valid: true},
	}
	searchImage, err := h.Q.GetImage(r.Context(), arg)
	if err != nil {
		http.Error(w, "Image not found", http.StatusNotFound)
	}

	http.ServeFile(w, r, searchImage.Filepath)
}

func (h *ImageHandler) HandleGetListImages(w http.ResponseWriter, r *http.Request) {
	rawUserID := r.Context().Value(UserIDKey)
	userId, ok := rawUserID.(int32)
	if !ok {
		log.Printf("Server Error: userID is not int 32")
		http.Error(w, "Server Error: userID is not int 32", http.StatusInternalServerError)
		return
	}
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 10
	}

	offset := (page - 1) * limit

	arg := dbgen.ListImagesParams{
		UserID: pgtype.Int4{Int32: userId, Valid: true},
		Limit:  int32(limit),
		Offset: int32(offset),
	}

	searchImages, err := h.Q.ListImages(r.Context(), arg)
	if err != nil {
		http.Error(w, "Image not found", http.StatusNotFound)
		return
	}

	if searchImages == nil {
		searchImages = []dbgen.Image{}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(searchImages)
}

func (h *ImageHandler) HandleDeleteImage(w http.ResponseWriter, r *http.Request) {
	rawUserID := r.Context().Value(UserIDKey)
	userId, ok := rawUserID.(int32)
	if !ok {
		log.Printf("Server Error: userID is not int 32")
		http.Error(w, "Server Error: userID is not int 32", http.StatusInternalServerError)
		return
	}
	imageIdStr := r.PathValue("id")
	imageID, err := strconv.Atoi(imageIdStr)
	if err != nil {
		http.Error(w, "Invalid image ID", http.StatusBadRequest)
		return
	}

	argGIP := dbgen.GetImageParams{
		ID:     int32(imageID),
		UserID: pgtype.Int4{Int32: userId, Valid: true},
	}

	targetImage, err := h.Q.GetImage(r.Context(), argGIP)
	if err != nil {
		http.Error(w, "Image not found", http.StatusNotFound)
		return
	}

	argDIP := dbgen.DeleteImageParams{
		ID:     int32(imageID),
		UserID: pgtype.Int4{Int32: userId, Valid: true},
	}
	err = h.Q.DeleteImage(r.Context(), argDIP)
	if err != nil {
		http.Error(w, "Failed to delete image from database", http.StatusInternalServerError)
		return
	}

	h.TaskQueue <- func() {
		err := os.Remove(targetImage.Filepath)
		if err != nil {
			log.Printf("Delete ERROR: fail not delete %s: %v\n", targetImage.Filepath, err)
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *ImageHandler) HandleDownloadImage(w http.ResponseWriter, r *http.Request) {
	rawUserID := r.Context().Value(UserIDKey)
	rawImageID := r.PathValue("id")
	userId, ok := rawUserID.(int32)
	if !ok {
		log.Printf("Server Error: userID is not int 32")
		http.Error(w, "Server Error: userID is not int 32", http.StatusInternalServerError)
		return
	}
	imageID, err := strconv.Atoi(rawImageID)
	if err != nil {
		http.Error(w, "Invalid image ID", http.StatusBadRequest)
		return
	}

	argGIP := dbgen.GetImageParams{
		ID:     int32(imageID),
		UserID: pgtype.Int4{Int32: userId, Valid: true},
	}
	targetImage, err := h.Q.GetImage(r.Context(), argGIP)
	if err != nil {
		http.Error(w, "Image not found", http.StatusNotFound)
		return
	}
	http.ServeFile(w, r, targetImage.Filepath)
}
