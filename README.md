# image-processing-service

---

## Overview

This backend service allows users to securely upload, manage, and transform images. It features built-in JWT authentication to ensure user data isolation. The core functionality includes a flexible image processing engine that supports on-demand geometric modifications (resizing, cropping, rotating) and advanced visual filtering (grayscale, sepia, invert, sharpen).

---

## Key Features

* **Secure Authentication:** JWT-based user registration and login endpoints protect the core API.
* **Isolated Gallery Management:** Users have exclusive access to upload, view, and delete their own image files.
* **On-the-Fly Processing:** Dynamically apply image transformations via simple JSON requests:
    * **Format Conversion:** Easily switch between file extensions (e.g., JPG to PNG).
    * **Visual Filters:** Apply Grayscale, sepia, invert, sharpen or adjustable Blur effects.
    * **Rotation:** Rotate images to correct orientation.
* **Robust Data Persistence:** All image metadata and file paths are safely stored in PostgreSQL using `sqlc` for type-safe database operations.

---

## Technologies Used

* **Backend:** Go (Golang)
* **Database:** PostgreSQL (with `sqlc` for type-safe SQL queries)
* **Authentication:** JWT (JSON Web Tokens)
* **Image Processing:** `disintegration/imaging` library for fast transformations
* **Storage:** Local file system for uploaded images

---

## API Endpoints

### Public Routes
* `POST /register` — Register a new user account.
* `POST /login` — Authenticate and receive a JWT token.

### Protected Routes (Requires `Authorization: Bearer <token>`)
**Gallery Management:**
* `GET /images` — Retrieve a list of all images uploaded by the authenticated user.
* `POST /images` — Upload a new image (requires `multipart/form-data`).
* `GET /images/{id}` — Get metadata for a specific image.
* `DELETE /images/{id}` — Delete an image from storage and the database.

**Image Processing:**
* `POST /images/{id}/transform` — Apply on-the-fly transformations. Accepts a JSON payload specifying format changes, rotation, or filters (grayscale, blur).
* `GET /images/{id}/download` — Download the original or processed image.

---
 **Dev Note:** A configured `test.http` file is included in the root directory. You can use it with the VS Code REST Client extension to instantly test all endpoints without writing any frontend code.