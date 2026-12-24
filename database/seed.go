package database

import (
	"pg002/model"

	"gorm.io/gorm"
)

func SeedCategories(db *gorm.DB) error {
	categories := []model.Category{
		{Name: "餐饮美食", Type: 2},
		{Name: "购物消费", Type: 2},
		{Name: "交通出行", Type: 2},
		{Name: "居家生活", Type: 2},
		{Name: "休闲娱乐", Type: 2},
		{Name: "医疗健康", Type: 2},
		{Name: "其他支出", Type: 2},
		{Name: "工资薪金", Type: 1},
		{Name: "兼职副业", Type: 1},
		{Name: "投资收益", Type: 1},
		{Name: "其他收入", Type: 1},
	}

	// 这里由你完成
	for _, category := range categories {
		err := db.Where("name=? AND type=? AND user_id IS NULL", category.Name, category.Type).FirstOrCreate(&category).Error
		if err != nil {
			return err
		}
	}
	return nil
}
