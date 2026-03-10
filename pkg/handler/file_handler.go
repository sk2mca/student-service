package handler

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"bms.com/pkg/service"
	miniogo "github.com/minio/minio-go/v7" // ← alias the package
)

type FileHandler struct {
	service service.StudentService
	minio   *miniogo.Client
	bucket  string
}

func NewFileHandler(service service.StudentService, minioClient *miniogo.Client) *FileHandler {
	return &FileHandler{service: service, minio: minioClient, bucket: "student-files"}
}

func (h *FileHandler) FileUpload(w http.ResponseWriter, r *http.Request) {
	fmt.Println("---------files-----------")
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Unable to parse form", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "File not found", http.StatusBadRequest)
		return
	}
	defer file.Close()

	_, err = h.minio.PutObject(
		context.Background(),
		h.bucket,
		header.Filename,
		file,
		header.Size,
		miniogo.PutObjectOptions{
			ContentType: header.Header.Get("Content-Type"),
		},
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("File uploaded successfully"))
}

func (h *FileHandler) FileDownload(w http.ResponseWriter, r *http.Request) {
	fileName := r.URL.Query().Get("file")

	object, err := h.minio.GetObject(
		context.Background(),
		h.bucket,
		fileName,
		miniogo.GetObjectOptions{},
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	stat, err := object.Stat()
	if err != nil {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Disposition", "attachment; filename="+fileName)
	w.Header().Set("Content-Type", stat.ContentType)
	io.Copy(w, object)
}

func (h *FileHandler) FileDelete(w http.ResponseWriter, r *http.Request) {
	fileName := r.URL.Query().Get("file")

	err := h.minio.RemoveObject(
		context.Background(),
		h.bucket,
		fileName,
		miniogo.RemoveObjectOptions{},
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("File deleted successfully"))
}
