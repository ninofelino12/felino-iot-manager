package handlers

import (
    "errors"
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"

    "github.com/ninofelino12/felino-iot-manager/backend/internal/models"
    "github.com/ninofelino12/felino-iot-manager/backend/internal/repository"
)

type ProjectHandler struct { repo *repository.ProjectRepository }

func NewProjectHandler(repo *repository.ProjectRepository) *ProjectHandler {
    return &ProjectHandler{repo: repo}
}

func (h *ProjectHandler) List(c *gin.Context) {
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
    offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
    if limit < 1 || limit > 100 { limit = 50 }
    if offset < 0 { offset = 0 }
    items, err := h.repo.List(c.Request.Context(), c.Query("search"), c.Query("status"), limit, offset)
    if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list projects"}); return }
    c.JSON(http.StatusOK, gin.H{"data": items, "limit": limit, "offset": offset})
}

func (h *ProjectHandler) Create(c *gin.Context) {
    var in models.ProjectInput
    if err := c.ShouldBindJSON(&in); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
    p, err := h.repo.Create(c.Request.Context(), in)
    if err != nil { c.JSON(http.StatusConflict, gin.H{"error": "could not create project; check unique slug"}); return }
    c.JSON(http.StatusCreated, gin.H{"data": p})
}

func (h *ProjectHandler) Get(c *gin.Context) {
    p, err := h.repo.Get(c.Request.Context(), c.Param("id"))
    if errors.Is(err, repository.ErrNotFound) { c.JSON(http.StatusNotFound, gin.H{"error": "project not found"}); return }
    if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "could not get project"}); return }
    c.JSON(http.StatusOK, gin.H{"data": p})
}

func (h *ProjectHandler) Update(c *gin.Context) {
    var in models.ProjectInput
    if err := c.ShouldBindJSON(&in); err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return }
    p, err := h.repo.Update(c.Request.Context(), c.Param("id"), in)
    if errors.Is(err, repository.ErrNotFound) { c.JSON(http.StatusNotFound, gin.H{"error": "project not found"}); return }
    if err != nil { c.JSON(http.StatusConflict, gin.H{"error": "could not update project"}); return }
    c.JSON(http.StatusOK, gin.H{"data": p})
}

func (h *ProjectHandler) Archive(c *gin.Context) {
    err := h.repo.Archive(c.Request.Context(), c.Param("id"))
    if errors.Is(err, repository.ErrNotFound) { c.JSON(http.StatusNotFound, gin.H{"error": "project not found"}); return }
    if err != nil { c.JSON(http.StatusInternalServerError, gin.H{"error": "could not archive project"}); return }
    c.JSON(http.StatusOK, gin.H{"message": "project archived"})
}
