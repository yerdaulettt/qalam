package admin

import "context"

type adminRepository interface {
	AddGenre(ctx context.Context, name string) error
	UpdateGenre(ctx context.Context, genreId int, name string) error
	DeleteGenre(ctx context.Context, genreId int) error
	AddBook(ctx context.Context, b NewBook, eventType string, event BookEvent) error
	UpdateBook(ctx context.Context, b BookUpdate, eventType string, event BookEvent) error
	DeleteBook(ctx context.Context, id int, eventType string, event BookDeleted) error
	AddAuthor(ctx context.Context, newAuthor NewAuthor) error
	UpdateAuthor(ctx context.Context, authorId int, newAuthor NewAuthor) error
	DeleteAuthor(ctx context.Context, id int, eventType string, event AuthorDeleted) error
}

type AdminService struct {
	repo adminRepository
}

func NewAdminService(r adminRepository) *AdminService {
	return &AdminService{repo: r}
}

func (s *AdminService) AddGenre(ctx context.Context, name string) error {
	if name == "" {
		return ErrEmpty
	}

	if err := s.repo.AddGenre(ctx, name); err != nil {
		return err
	}

	return nil
}

func (s *AdminService) UpdateGenre(ctx context.Context, genreId int, name string) error {
	if name == "" {
		return ErrEmpty
	}

	if err := s.repo.UpdateGenre(ctx, genreId, name); err != nil {
		return err
	}

	return nil
}

func (s *AdminService) DeleteGenre(ctx context.Context, genreId int) error {
	if err := s.repo.DeleteGenre(ctx, genreId); err != nil {
		return err
	}

	return nil
}

func (s *AdminService) AddBook(ctx context.Context, b NewBook) error {
	if b.Name == "" || b.Description == "" || b.AuthorId == 0 || len(b.Genres) == 0 {
		return ErrEmpty
	}

	err := s.repo.AddBook(ctx, b, "book.added", BookEvent{AuthorId: b.AuthorId, Name: b.Name})
	if err != nil {
		return err
	}

	return nil
}

func (s *AdminService) UpdateBook(ctx context.Context, b BookUpdate) error {
	err := s.repo.UpdateBook(ctx, b, "book.updated", BookEvent{BookId: b.Id, AuthorId: b.AuthorId, Name: b.Name})
	if err != nil {
		return err
	}

	return nil
}

func (s *AdminService) DeleteBook(ctx context.Context, id int) error {
	err := s.repo.DeleteBook(ctx, id, "book.deleted", BookDeleted{BookId: id})
	if err != nil {
		return err
	}

	return nil
}

func (s *AdminService) AddAuthor(ctx context.Context, newAuthor NewAuthor) error {
	if newAuthor.Name == "" || newAuthor.Surname == "" || newAuthor.About == "" {
		return ErrEmpty
	}

	if err := s.repo.AddAuthor(ctx, newAuthor); err != nil {
		return err
	}

	return nil
}

func (s *AdminService) UpdateAuthor(ctx context.Context, authorId int, newAuthor NewAuthor) error {
	err := s.repo.UpdateAuthor(ctx, authorId, newAuthor)
	if err != nil {
		return err
	}

	return nil
}

func (s *AdminService) DeleteAuthor(ctx context.Context, id int) error {
	err := s.repo.DeleteAuthor(ctx, id, "author.deleted", AuthorDeleted{AuthorId: id})
	if err != nil {
		return err
	}

	return nil
}
