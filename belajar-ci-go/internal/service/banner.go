package service

import (
	"context"
	"fmt"
	"mime/multipart"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/upload"
)

type BannerService struct {
	queries  *generated.Queries
	uploader *upload.Uploader
}

func NewBannerService(q *generated.Queries, u *upload.Uploader) *BannerService {
	return &BannerService{queries: q, uploader: u}
}

func (s *BannerService) ListActive(ctx context.Context) ([]generated.Banner, error) {
	return s.queries.ListActiveBanners(ctx)
}

func (s *BannerService) ListAll(ctx context.Context) ([]generated.Banner, error) {
	return s.queries.ListAllBanners(ctx)
}

func (s *BannerService) Create(ctx context.Context, judul, link string, urutan int32, isActive bool, image *multipart.FileHeader) (int64, error) {
	filename, err := s.uploader.Save(image)
	if err != nil {
		return 0, fmt.Errorf("upload image: %w", err)
	}

	result, err := s.queries.CreateBanner(ctx, generated.CreateBannerParams{
		Judul:    judul,
		Gambar:   filename,
		Link:     link,
		Urutan:   urutan,
		IsActive: isActive,
	})
	if err != nil {
		return 0, fmt.Errorf("create banner: %w", err)
	}

	id, _ := result.LastInsertId()
	return id, nil
}

func (s *BannerService) Update(ctx context.Context, id int32, judul, link string, urutan int32, isActive bool, image *multipart.FileHeader) error {
	if image != nil {
		oldBanner, err := s.queries.GetBanner(ctx, id)
		if err == nil && oldBanner.Gambar != "" {
			s.uploader.Delete(oldBanner.Gambar)
		}

		filename, err := s.uploader.Save(image)
		if err != nil {
			return fmt.Errorf("upload image: %w", err)
		}

		return s.queries.UpdateBannerWithImage(ctx, generated.UpdateBannerWithImageParams{
			Judul:    judul,
			Gambar:   filename,
			Link:     link,
			Urutan:   urutan,
			IsActive: isActive,
			ID:       id,
		})
	}

	return s.queries.UpdateBanner(ctx, generated.UpdateBannerParams{
		Judul:    judul,
		Link:     link,
		Urutan:   urutan,
		IsActive: isActive,
		ID:       id,
	})
}

func (s *BannerService) Delete(ctx context.Context, id int32) error {
	banner, err := s.queries.GetBanner(ctx, id)
	if err == nil && banner.Gambar != "" {
		s.uploader.Delete(banner.Gambar)
	}
	return s.queries.DeleteBanner(ctx, id)
}
