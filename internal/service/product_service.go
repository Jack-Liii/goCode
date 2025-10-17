package service

import (
	"errors"

	"gocode/internal/model"
	"gocode/internal/repository"
)

// ProductService 产品业务逻辑层
type ProductService struct {
	productRepo *repository.ProductRepository
}

// NewProductService 创建产品服务
func NewProductService() *ProductService {
	return &ProductService{
		productRepo: repository.NewProductRepository(),
	}
}

// Create 创建产品
func (s *ProductService) Create(req *model.CreateProductRequest) (*model.Product, error) {
	// 验证价格和库存
	if req.Price <= 0 {
		return nil, errors.New("价格必须大于0")
	}
	if req.Stock < 0 {
		return nil, errors.New("库存不能为负数")
	}

	// 创建产品
	product := &model.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		Category:    req.Category,
		Status:      1,
	}

	if err := s.productRepo.Create(product); err != nil {
		return nil, err
	}

	return product, nil
}

// GetByID 根据ID获取产品
func (s *ProductService) GetByID(id uint) (*model.Product, error) {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, errors.New("产品不存在")
	}

	return product, nil
}

// List 获取产品列表
func (s *ProductService) List(query *model.ProductListQuery) ([]model.Product, int64, error) {
	return s.productRepo.List(query)
}

// Update 更新产品
func (s *ProductService) Update(id uint, req *model.UpdateProductRequest) (*model.Product, error) {
	// 检查产品是否存在
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, errors.New("产品不存在")
	}

	// 更新字段
	if req.Name != "" {
		product.Name = req.Name
	}

	if req.Description != "" {
		product.Description = req.Description
	}

	if req.Price != nil {
		if *req.Price <= 0 {
			return nil, errors.New("价格必须大于0")
		}
		product.Price = *req.Price
	}

	if req.Stock != nil {
		if *req.Stock < 0 {
			return nil, errors.New("库存不能为负数")
		}
		product.Stock = *req.Stock
	}

	if req.Category != "" {
		product.Category = req.Category
	}

	if req.Status != nil {
		product.Status = *req.Status
	}

	// 更新数据库
	if err := s.productRepo.Update(product); err != nil {
		return nil, err
	}

	return product, nil
}

// Delete 删除产品
func (s *ProductService) Delete(id uint) error {
	// 检查产品是否存在
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return err
	}
	if product == nil {
		return errors.New("产品不存在")
	}

	return s.productRepo.Delete(id)
}

// IncreaseStock 增加库存
func (s *ProductService) IncreaseStock(id uint, amount int) error {
	if amount <= 0 {
		return errors.New("增加数量必须大于0")
	}

	// 检查产品是否存在
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return err
	}
	if product == nil {
		return errors.New("产品不存在")
	}

	return s.productRepo.UpdateStock(id, amount)
}

// DecreaseStock 减少库存
func (s *ProductService) DecreaseStock(id uint, amount int) error {
	if amount <= 0 {
		return errors.New("减少数量必须大于0")
	}

	// 检查产品是否存在
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		return err
	}
	if product == nil {
		return errors.New("产品不存在")
	}

	// 检查库存是否足够
	if product.Stock < amount {
		return errors.New("库存不足")
	}

	return s.productRepo.UpdateStock(id, -amount)
}
