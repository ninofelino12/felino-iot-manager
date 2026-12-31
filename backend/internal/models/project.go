package models

import "time"

type Project struct {
    ID          string    `json:"id"`
    Slug        string    `json:"slug"`
    Name        string    `json:"name"`
    Description string    `json:"description"`
    Category    string    `json:"category"`
    Status      string    `json:"status"`
    Tags        []string  `json:"tags"`
    ImageURL    *string   `json:"image_url,omitempty"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

type ProjectInput struct {
    Slug        string   `json:"slug" binding:"required,min=2,max=120"`
    Name        string   `json:"name" binding:"required,min=2,max=200"`
    Description string   `json:"description"`
    Category    string   `json:"category"`
    Status      string   `json:"status"`
    Tags        []string `json:"tags"`
    ImageURL    *string  `json:"image_url"`
}
