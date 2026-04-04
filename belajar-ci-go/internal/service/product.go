package service

import (
	"context"
	"database/sql"
	"fmt"
	"mime/multipart"

	"github.com/fajarardhihaqi/belajar-ci-go/db/generated"
	"github.com/fajarardhihaqi/belajar-ci-go/internal/upload"
)

type ProductService struct {
	queries  *generated.Queries
	uploader *upload.Uploader
}

func NewProductService(q *generated.Queries, u *upload.Uploader) *ProductService {
	return &ProductService{queries: q, uploader: u}
}

type CreateProductInput struct {
	IDKategori int32
	NamaProduk string
	Kode       string
	Harga      int32
	Dimensi    string
	Warna      string
	Material   string
	Keterangan string
	Stok       int32
	BeratGram  int32
	Brand      string
	Slug       string
	Image      *multipart.FileHeader
}

type UpdateProductInput struct {
	IDKategori int32
	NamaProduk string
	Kode       string
	Harga      int32
	Dimensi    string
	Warna      string
	Material   string
	Keterangan string
	Stok       int32
	BeratGram  int32
	Brand      string
	Slug       string
	Image      *multipart.FileHeader
}

func (s *ProductService) List(ctx context.Context) ([]generated.ListProductsRow, error) {
	return s.queries.ListProducts(ctx)
}

func (s *ProductService) ListByCategory(ctx context.Context, categoryID int32) ([]generated.ListProductsByCategoryRow, error) {
	return s.queries.ListProductsByCategory(ctx, categoryID)
}

func (s *ProductService) Get(ctx context.Context, id int32) (generated.GetProductRow, error) {
	return s.queries.GetProduct(ctx, id)
}

func (s *ProductService) GetBySlug(ctx context.Context, slug string) (generated.GetProductBySlugRow, error) {
	return s.queries.GetProductBySlug(ctx, slug)
}

func (s *ProductService) ListFlashSale(ctx context.Context, limit int32) ([]generated.ListFlashSaleProductsRow, error) {
	return s.queries.ListFlashSaleProducts(ctx, limit)
}

func (s *ProductService) ListNewest(ctx context.Context, limit int32) ([]generated.ListNewestProductsRow, error) {
	return s.queries.ListNewestProducts(ctx, limit)
}

func (s *ProductService) ListTopSelling(ctx context.Context, limit int32) ([]generated.ListTopSellingProductsRow, error) {
	return s.queries.ListTopSellingProducts(ctx, limit)
}

func (s *ProductService) Create(ctx context.Context, input CreateProductInput) (int64, error) {
	var gambar sql.NullString
	if input.Image != nil {
		filename, err := s.uploader.Save(input.Image)
		if err != nil {
			return 0, fmt.Errorf("upload image: %w", err)
		}
		gambar = sql.NullString{String: filename, Valid: true}
	}

	result, err := s.queries.CreateProduct(ctx, generated.CreateProductParams{
		IDKategori: input.IDKategori,
		NamaProduk: input.NamaProduk,
		Kode:       input.Kode,
		Harga:      input.Harga,
		Dimensi:    input.Dimensi,
		Warna:      input.Warna,
		Material:   input.Material,
		Keterangan: sql.NullString{String: input.Keterangan, Valid: input.Keterangan != ""},
		Gambar:     gambar,
		Stok:       input.Stok,
		BeratGram:  input.BeratGram,
		Brand:      input.Brand,
		Slug:       input.Slug,
	})
	if err != nil {
		return 0, fmt.Errorf("create product: %w", err)
	}

	id, _ := result.LastInsertId()
	return id, nil
}

func (s *ProductService) Update(ctx context.Context, id int32, input UpdateProductInput) error {
	if input.Image != nil {
		oldImage, err := s.queries.GetProductMainImage(ctx, id)
		if err == nil && oldImage.Valid {
			s.uploader.Delete(oldImage.String)
		}

		filename, err := s.uploader.Save(input.Image)
		if err != nil {
			return fmt.Errorf("upload image: %w", err)
		}

		return s.queries.UpdateProductWithImage(ctx, generated.UpdateProductWithImageParams{
			IDKategori: input.IDKategori,
			NamaProduk: input.NamaProduk,
			Kode:       input.Kode,
			Harga:      input.Harga,
			Dimensi:    input.Dimensi,
			Warna:      input.Warna,
			Material:   input.Material,
			Keterangan: sql.NullString{String: input.Keterangan, Valid: input.Keterangan != ""},
			Gambar:     sql.NullString{String: filename, Valid: true},
			Stok:       input.Stok,
			BeratGram:  input.BeratGram,
			Brand:      input.Brand,
			Slug:       input.Slug,
			IDProduk:   id,
		})
	}

	return s.queries.UpdateProduct(ctx, generated.UpdateProductParams{
		IDKategori: input.IDKategori,
		NamaProduk: input.NamaProduk,
		Kode:       input.Kode,
		Harga:      input.Harga,
		Dimensi:    input.Dimensi,
		Warna:      input.Warna,
		Material:   input.Material,
		Keterangan: sql.NullString{String: input.Keterangan, Valid: input.Keterangan != ""},
		Stok:       input.Stok,
		BeratGram:  input.BeratGram,
		Brand:      input.Brand,
		Slug:       input.Slug,
		IDProduk:   id,
	})
}

func (s *ProductService) Delete(ctx context.Context, id int32) error {
	img, err := s.queries.GetProductMainImage(ctx, id)
	if err == nil && img.Valid {
		s.uploader.Delete(img.String)
	}
	return s.queries.DeleteProduct(ctx, id)
}

func (s *ProductService) Categories(ctx context.Context) ([]generated.ListCategoriesRow, error) {
	return s.queries.ListCategories(ctx)
}
