package repository

import (
	"errors"

	"gorm.io/gorm"

	"gocode/internal/model"
	"gocode/pkg/database"
)

// ProductRepository 产品数据访问层
type ProductRepository struct {
	db *gorm.DB
}

// NewProductRepository 创建产品仓储
func NewProductRepository() *ProductRepository {
	return &ProductRepository{
		db: database.GetDB(),
	}
}

// Create 创建产品
func (r *ProductRepository) Create(product *model.Product) error {
	return r.db.Create(product).Error
}

// GetByID 根据ID获取产品
func (r *ProductRepository) GetByID(id uint) (*model.Product, error) {
	var product model.Product
	err := r.db.First(&product, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &product, nil
}

// List 获取产品列表
func (r *ProductRepository) List(query *model.ProductListQuery) ([]model.Product, int64, error) {
	var products []model.Product
	var total int64

	db := r.db.Model(&model.Product{})

	// 分类筛选
	if query.Category != "" {
		db = db.Where("category = ?", query.Category)
	}

	// 关键词搜索
	if query.Keyword != "" {
		db = db.Where("name LIKE ? OR description LIKE ?",
			"%"+query.Keyword+"%", "%"+query.Keyword+"%")
	}

	// 计算总数
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 默认分页参数
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 10
	}

	// 分页查询
	offset := (query.Page - 1) * query.PageSize
	err := db.Offset(offset).Limit(query.PageSize).Find(&products).Error
	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// Update 更新产品
func (r *ProductRepository) Update(product *model.Product) error {
	return r.db.Save(product).Error
}

// Delete 删除产品（软删除）
func (r *ProductRepository) Delete(id uint) error {
	return r.db.Delete(&model.Product{}, id).Error
}

// UpdateStock 更新库存
func (r *ProductRepository) UpdateStock(id uint, delta int) error {
	return r.db.Model(&model.Product{}).
		Where("id = ?", id).
		UpdateColumn("stock", gorm.Expr("stock + ?", delta)).Error
}

// GetByCategory 根据分类获取产品
func (r *ProductRepository) GetByCategory(category string) ([]model.Product, error) {
	var products []model.Product
	err := r.db.Where("category = ? AND status = ?", category, 1).Find(&products).Error
	return products, err
}
