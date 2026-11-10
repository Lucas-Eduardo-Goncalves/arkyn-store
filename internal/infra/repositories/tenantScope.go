package repositories

import "gorm.io/gorm"

func byTenant(tenantId string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("tenant_id = ?", tenantId)
	}
}
