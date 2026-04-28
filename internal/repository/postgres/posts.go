package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/user/goblog/internal/domain"
)

type PostRepository struct {
	db *sql.DB
}

func NewPostRepository(db *sql.DB) *PostRepository {
	return &PostRepository{db: db}
}

func (r *PostRepository) Create(ctx context.Context, post *domain.Post) error {
	query := `INSERT INTO posts (title, slug, content, author_id, published) VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at, updated_at`
	return r.db.QueryRowContext(ctx, query, post.Title, post.Slug, post.Content, post.AuthorID, post.Published).Scan(&post.ID, &post.CreatedAt, &post.UpdatedAt)
}

func (r *PostRepository) GetByID(ctx context.Context, id int) (*domain.Post, error) {
	post := &domain.Post{}
	query := `SELECT id, title, slug, content, author_id, published, created_at, updated_at FROM posts WHERE id = $1`
	err := r.db.QueryRowContext(ctx, query, id).Scan(&post.ID, &post.Title, &post.Slug, &post.Content, &post.AuthorID, &post.Published, &post.CreatedAt, &post.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return post, nil
}

func (r *PostRepository) GetBySlug(ctx context.Context, slug string) (*domain.Post, error) {
	post := &domain.Post{}
	query := `SELECT id, title, slug, content, author_id, published, created_at, updated_at FROM posts WHERE slug = $1`
	err := r.db.QueryRowContext(ctx, query, slug).Scan(&post.ID, &post.Title, &post.Slug, &post.Content, &post.AuthorID, &post.Published, &post.CreatedAt, &post.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return post, nil
}

func (r *PostRepository) List(ctx context.Context, offset, limit int, authorID *int, published *bool) ([]*domain.Post, error) {
	query := `SELECT id, title, slug, content, author_id, published, created_at, updated_at FROM posts WHERE 1=1`
	var args []interface{}
	argID := 1

	if authorID != nil {
		query += fmt.Sprintf(" AND author_id = $%d", argID)
		args = append(args, *authorID)
		argID++
	}

	if published != nil {
		query += fmt.Sprintf(" AND published = $%d", argID)
		args = append(args, *published)
		argID++
	}

	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argID, argID+1)
	args = append(args, limit, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*domain.Post
	for rows.Next() {
		post := &domain.Post{}
		if err := rows.Scan(&post.ID, &post.Title, &post.Slug, &post.Content, &post.AuthorID, &post.Published, &post.CreatedAt, &post.UpdatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

func (r *PostRepository) Update(ctx context.Context, post *domain.Post) error {
	query := `UPDATE posts SET title = $1, slug = $2, content = $3, published = $4, updated_at = CURRENT_TIMESTAMP WHERE id = $5`
	_, err := r.db.ExecContext(ctx, query, post.Title, post.Slug, post.Content, post.Published, post.ID)
	return err
}

func (r *PostRepository) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM posts WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
