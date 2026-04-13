package handlers

import (
	"encoding/json"
	"image"
	"image-processing-service/db/dbgen"
	"image/color"
	"log"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type TransformParams struct {
	Resize  *ResizeParams  `json:"resize,omitempty"`
	Crop    *CropParams    `json:"crop,omitempty"`
	Rotate  *float64       `json:"rotate,omitempty"`
	Format  string         `json:"format,omitempty"`
	Filters *FiltersParams `json:"filters,omitempty"`
	Flip    string         `json:"flip,omitempty"`
}

type TransformRequest struct {
	Transformations TransformParams `json:"transformations"`
}
type CropParams struct {
	Width  int `json:"width"`
	Height int `json:"height"`
	X      int `json:"x"`
	Y      int `json:"y"`
}
type ResizeParams struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}
type FiltersParams struct {
	Grayscale bool    `json:"grayscale"`
	Sepia     bool    `json:"sepia"`
	Blur      float64 `json:"blur"`
	Invert    bool    `json:"invert"`
	Sharpen   float64 `json:"sharpen"`
}

func (h *ImageHandler) ImageTransform(w http.ResponseWriter, r *http.Request) {
	var req TransformRequest
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid image ID", http.StatusBadRequest)
		return
	}
	rawUserID := r.Context().Value(UserIDKey)
	userID, ok := rawUserID.(int32)
	if !ok {
		log.Printf("Server Error: userID is not int 32")
		http.Error(w, "Server Error: userID is not int 32", http.StatusInternalServerError)
		return
	}
	argGIP := dbgen.GetImageParams{
		ID:     int32(id),
		UserID: pgtype.Int4{Int32: userID, Valid: true},
	}

	searchImages, err := h.Q.GetImage(r.Context(), argGIP)
	if err != nil {
		http.Error(w, "Image not found", http.StatusNotFound)
		return
	}

	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	img, err := imaging.Open(searchImages.Filepath)
	if err != nil {
		http.Error(w, "Image not open", http.StatusInternalServerError)
	}

	if req.Transformations.Resize != nil {
		w := req.Transformations.Resize.Width
		h := req.Transformations.Resize.Height

		img = imaging.Resize(img, w, h, imaging.Lanczos)
	}

	if req.Transformations.Crop != nil {
		rect := image.Rect(
			req.Transformations.Crop.X,
			req.Transformations.Crop.Y,
			req.Transformations.Crop.X+req.Transformations.Crop.Width,
			req.Transformations.Crop.Y+req.Transformations.Crop.Height,
		)
		img = imaging.Crop(img, rect)
	}

	if req.Transformations.Filters != nil {
		if req.Transformations.Filters.Grayscale == true {
			img = imaging.Grayscale(img)
		}
		if req.Transformations.Filters.Sepia == true {
			img = imaging.Blur(img, 5.5)
		}
		if req.Transformations.Filters.Invert {
			img = imaging.Invert(img)
		}
		if req.Transformations.Filters.Sharpen > 0 {
			img = imaging.Sharpen(img, req.Transformations.Filters.Sharpen)
		}
		if req.Transformations.Filters.Blur > 0 {
			img = imaging.Blur(img, req.Transformations.Filters.Blur)
		}
	}

	if req.Transformations.Flip == "horizontal" {
		img = imaging.FlipH(img)
	} else if req.Transformations.Flip == "vertical" {
		img = imaging.FlipV(img)
	}

	if req.Transformations.Rotate != nil {
		img = imaging.Rotate(img, *req.Transformations.Rotate, color.Transparent)
	}

	//format
	var newFormat string
	if req.Transformations.Format != "" {
		requestedFormat := req.Transformations.Format
		newFormat = "uploads/" + searchImages.Filename + "." + requestedFormat
		searchImages.Filepath = newFormat
	}
	//

	ext := filepath.Ext(searchImages.Filepath)

	newPath := filepath.Join("uploads", uuid.New().String()+"-processed"+ext)

	err = imaging.Save(img, newPath)
	if err != nil {
		http.Error(w, "Image not saved", http.StatusInternalServerError)
		return
	}

	argCIP := dbgen.CreateImageParams{
		UserID:   pgtype.Int4{Int32: userID, Valid: true},
		Filename: filepath.Base(newPath),
		Filepath: newPath,
	}

	newImage, err := h.Q.CreateImage(r.Context(), argCIP)
	if err != nil {
		http.Error(w, "Failed to save to database", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newImage)

}
