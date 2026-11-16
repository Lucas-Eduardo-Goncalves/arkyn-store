package scopes

import "gorm.io/gorm"

func ByTenant(tenantId string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("tenant_id = ?", tenantId)
	}
}
