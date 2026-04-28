package postgres

import (
	"context"
	"database/sql"
	"errors"
	"github.com/user/goblog/internal/domain"
)

type TagRepository struct {
	db *sql.DB
}

func NewTagRepository(db *sql.DB) *TagRepository {
	return &TagRepository{db: db}
}

func (r *TagRepository) Create(ctx context.Context, tag *domain.Tag) error {
	query := `INSERT INTO tags (name) VALUES ($1) RETURNING id`
	return r.db.QueryRowContext(ctx, query, tag.Name).Scan(&tag.ID)
}

func (r *TagRepository) List(ctx context.Context) ([]*domain.Tag, error) {
	query := `SELECT id, name FROM tags`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []*domain.Tag
	for rows.Next() {
		tag := &domain.Tag{}
		if err := rows.Scan(&tag.ID, &tag.Name); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, nil
}

func (r *TagRepository) GetByName(ctx context.Context, name string) (*domain.Tag, error) {
	tag := &domain.Tag{}
	query := `SELECT id, name FROM tags WHERE name = $1`
	err := r.db.QueryRowContext(ctx, query, name).Scan(&tag.ID, &tag.Name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return tag, nil
}
