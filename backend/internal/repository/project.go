package repository

import (
    "context"
    "errors"
    "strings"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"

    "github.com/ninofelino12/felino-iot-manager/backend/internal/models"
)

var ErrNotFound = errors.New("project not found")

type ProjectRepository struct { db *pgxpool.Pool }

func NewProjectRepository(db *pgxpool.Pool) *ProjectRepository {
    return &ProjectRepository{db: db}
}

func (r *ProjectRepository) List(ctx context.Context, search, status string, limit, offset int) ([]models.Project, error) {
    rows, err := r.db.Query(ctx, `
        SELECT id::text, slug, name, description, category, status, tags, image_url, created_at, updated_at
        FROM projects
        WHERE ($1 = '' OR name ILIKE '%' || $1 || '%' OR description ILIKE '%' || $1 || '%')
          AND ($2 = '' OR status = $2)
        ORDER BY updated_at DESC LIMIT $3 OFFSET $4`, search, status, limit, offset)
    if err != nil { return nil, err }
    defer rows.Close()

    items := make([]models.Project, 0)
    for rows.Next() {
        var p models.Project
        if err := rows.Scan(&p.ID, &p.Slug, &p.Name, &p.Description, &p.Category, &p.Status, &p.Tags, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt); err != nil {
            return nil, err
        }
        items = append(items, p)
    }
    return items, rows.Err()
}

func (r *ProjectRepository) Get(ctx context.Context, id string) (models.Project, error) {
    var p models.Project
    err := r.db.QueryRow(ctx, `
        SELECT id::text, slug, name, description, category, status, tags, image_url, created_at, updated_at
        FROM projects WHERE id = $1`, id).
        Scan(&p.ID, &p.Slug, &p.Name, &p.Description, &p.Category, &p.Status, &p.Tags, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt)
    if errors.Is(err, pgx.ErrNoRows) { return p, ErrNotFound }
    return p, err
}

func (r *ProjectRepository) Create(ctx context.Context, in models.ProjectInput) (models.Project, error) {
    status := normalizeStatus(in.Status)
    category := in.Category
    if category == "" { category = "general" }
    tags := in.Tags
    if tags == nil { tags = []string{} }
    var p models.Project
    err := r.db.QueryRow(ctx, `
        INSERT INTO projects (slug, name, description, category, status, tags, image_url)
        VALUES ($1,$2,$3,$4,$5,$6,$7)
        RETURNING id::text, slug, name, description, category, status, tags, image_url, created_at, updated_at`,
        strings.ToLower(in.Slug), in.Name, in.Description, category, status, tags, in.ImageURL).
        Scan(&p.ID, &p.Slug, &p.Name, &p.Description, &p.Category, &p.Status, &p.Tags, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt)
    return p, err
}

func (r *ProjectRepository) Update(ctx context.Context, id string, in models.ProjectInput) (models.Project, error) {
    var p models.Project
    err := r.db.QueryRow(ctx, `
        UPDATE projects SET slug=$2, name=$3, description=$4, category=$5, status=$6, tags=$7, image_url=$8
        WHERE id=$1
        RETURNING id::text, slug, name, description, category, status, tags, image_url, created_at, updated_at`,
        id, strings.ToLower(in.Slug), in.Name, in.Description, defaultCategory(in.Category), normalizeStatus(in.Status), in.Tags, in.ImageURL).
        Scan(&p.ID, &p.Slug, &p.Name, &p.Description, &p.Category, &p.Status, &p.Tags, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt)
    if errors.Is(err, pgx.ErrNoRows) { return p, ErrNotFound }
    return p, err
}

func (r *ProjectRepository) Archive(ctx context.Context, id string) error {
    tag, err := r.db.Exec(ctx, `UPDATE projects SET status='archived' WHERE id=$1`, id)
    if err != nil { return err }
    if tag.RowsAffected() == 0 { return ErrNotFound }
    return nil
}

func normalizeStatus(s string) string {
    switch s {
    case "planning", "development", "testing", "active", "maintenance", "archived":
        return s
    default:
        return "planning"
    }
}
func defaultCategory(s string) string { if s == "" { return "general" }; return s }
